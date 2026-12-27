package qserver

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync/atomic"

	tea "charm.land/bubbletea/v2"
	"github.com/gliderlabs/ssh"
	"github.com/jorgefuertes/QDAAD/internal/catalogue"
	"github.com/jorgefuertes/QDAAD/internal/qserver/store"
	"github.com/jorgefuertes/QDAAD/internal/screen"
	"github.com/jorgefuertes/QDAAD/internal/vm"
)

// One player, from the handshake to the hangup.
//
// What a session owns is a screen and the goroutine the adventure runs in.
// What it must not do is take anything else down with it: a broken adventure,
// a panic in a condact or a player who pulls the cable are one session's
// problem, and twenty other people are mid-turn.

// conn is a connection that is being played on.
//
// Named for the connection and not for the session, which is the word for
// it, because internal/session is the package that opens an adventure and
// this file would have to rename one of the two.
type conn struct {
	id     uint64
	server *Server
	ssh    ssh.Session
	screen *screen.Screen
	// remote is the address, kept for the log after the session has gone.
	remote string

	// who is the player once they have signed in, for the lines the shutdown
	// and the panic handler write: both of them run on another goroutine, so
	// it is read and written by two and kept where that is safe.
	who atomic.Pointer[string]
}

// named records who signed in, so that what the server says about this session
// says their name.
func (p *conn) named(name string) { p.who.Store(&name) }

// name is who is playing, or the address where nobody has signed in yet.
func (p *conn) name() string {
	if who := p.who.Load(); who != nil {
		return *who
	}

	return p.remote
}

// nextSession numbers them, for the log. A number and not an address: two
// players behind one router are one address and two games.
var nextSession atomic.Uint64

// handle is the ssh.Handler: everything that happens to one connection.
func (s *Server) handle(sess ssh.Session) {
	id := nextSession.Add(1)
	remote := remoteHost(sess)

	// A panic in here is one player's game and not the server's. Without this
	// the runtime takes the whole process down and everybody else loses the
	// turn they were in.
	defer func() {
		if r := recover(); r != nil {
			s.cfg.Log.Error("[#%d] the session panicked and was dropped: %v", id, r)
			_, _ = fmt.Fprintln(sess, "\r\nSomething in here broke. Your game is saved; please come back.\r")
			_ = sess.Exit(1)
		}
	}()

	pty, windows, isPty := sess.Pty()
	if !isPty {
		// Nothing to draw on. "ssh host" without a terminal, or a client
		// asking to run a command.
		s.cfg.Log.Debug("[#%d] %s asked for no terminal", id, remote)
		say(sess, "This server draws a screen, so it needs a terminal.",
			"Try: ssh -t "+hostFrom(sess)+"")
		_ = sess.Exit(1)

		return
	}

	if len(sess.Command()) > 0 {
		s.cfg.Log.Debug("[#%d] %s asked to run %q", id, remote, strings.Join(sess.Command(), " "))
		say(sess, "There are no commands here, only adventures.",
			"Try: ssh -t "+hostFrom(sess))
		_ = sess.Exit(1)

		return
	}

	if !s.takeSeat(sess, id, remote) {
		return
	}

	defer s.giveSeat(remote)

	s.cfg.Log.Info("[#%d] %s connected on a %s of %dx%d, client %q",
		id, remote, pty.Term, pty.Window.Width, pty.Window.Height, clientOf(sess))

	player := &conn{
		id: id, server: s, ssh: sess,
		screen: screen.New(), remote: remote,
	}

	s.remember(player)
	defer s.forget(player)

	// The window-change requests, which on a terminal would be SIGWINCH.
	// Started before Play because the first ones can arrive before the program
	// exists, and Screen.Resize remembers the size either way.
	go forwardWindowSize(windows, player.screen)

	// And the server going down, which every session has to hear about: a
	// restart that costs nobody their game is the point of the autosave.
	go player.watchShutdown()

	if err := player.play(pty); err != nil && !wentAway(err) {
		s.cfg.Log.Error("[#%d] %v", id, err)
	}

	s.cfg.Log.Info("[#%d] %s left", id, player.name())
}

// play is the one Bubble Tea program this session runs, for its whole life.
//
// See the package comment for why there is exactly one. The menu and the
// adventures are both drawn inside it, which is what the closure is: Play
// starts the program and calls this back on a goroutine of its own once the
// terminal is big enough.
func (p *conn) play(pty ssh.Pty) error {
	return p.screen.Play(func(console vm.Console) error {
		return p.lobby(console)
	}, Options(p.ssh, pty, p.server.cfg.Images)...)
}

// watchShutdown tells the player the server is going down and lets the screen
// go, which brings the adventure's goroutine back out of whatever it is
// waiting for.
func (p *conn) watchShutdown() {
	select {
	case <-p.server.going:
		p.server.cfg.Log.Debug("[#%d] %s told the server is going down", p.id, p.name())
		_, _ = fmt.Fprint(p.ssh, "\r\nThe server is going down. Your game is saved.\r\n")
		p.stop()

	case <-p.ssh.Context().Done():
		// The ordinary end of a session. Nothing to say.
	}
}

// stop lets the screen go. Safe more than once, which it has to be: a shutdown
// and a disconnection can arrive together.
func (p *conn) stop() { p.screen.Stop() }

// wentAway says whether an error from Play is a player leaving rather than
// something going wrong.
//
// Every session ends this way. The context behind the program is the SSH
// session's, so a client that disconnects cancels it and Run comes back with
// ErrProgramKilled — which is the ordinary end of a game and not a line for
// the error log. Reported as one, every single player who closed their window
// would look like a fault.
func wentAway(err error) bool {
	return errors.Is(err, tea.ErrProgramKilled) ||
		errors.Is(err, tea.ErrInterrupted) ||
		errors.Is(err, context.Canceled) ||
		errors.Is(err, io.EOF)
}

// takeSeat claims one of the server's places, or turns the player away with a
// sentence rather than by hanging up.
func (s *Server) takeSeat(sess ssh.Session, id uint64, remote string) bool {
	s.mu.Lock()

	if s.cfg.MaxPerHost > 0 && s.perHost[remote] >= s.cfg.MaxPerHost {
		s.mu.Unlock()
		s.cfg.Log.Warning("[#%d] %s already has %d sessions", id, remote, s.cfg.MaxPerHost)
		say(sess, "You already have as many games open here as this server allows.")
		_ = sess.Exit(1)

		return false
	}

	s.perHost[remote]++
	s.mu.Unlock()

	select {
	case s.seats <- struct{}{}:
		return true
	default:
		s.mu.Lock()
		s.perHost[remote]--
		s.mu.Unlock()

		s.cfg.Log.Warning("[#%d] %s turned away: all %d seats are taken", id, remote, cap(s.seats))
		say(sess, "This server is full. Please try again shortly.")
		_ = sess.Exit(1)

		return false
	}
}

func (s *Server) giveSeat(remote string) {
	<-s.seats

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.perHost[remote]--; s.perHost[remote] <= 0 {
		delete(s.perHost, remote)
	}
}

func (s *Server) remember(p *conn) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.sessions[p] = struct{}{}
}

func (s *Server) forget(p *conn) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.sessions, p)
}

func (s *Server) catalogue() *catalogue.Catalogue { return s.cfg.Catalogue }

// say writes a line or two to a session that is about to be shut, with the
// line endings a terminal in raw mode needs: a client that asked for a pty has
// its own newline handling turned off, so "\n" alone walks down the screen
// without going back to the left.
func say(sess ssh.Session, lines ...string) {
	for _, line := range lines {
		_, _ = fmt.Fprint(sess, line+"\r\n")
	}
}

// remoteHost is the address without its port, which is what a per-host count
// has to be keyed by: every connection from one machine has a different port.
func remoteHost(sess ssh.Session) string {
	addr := sess.RemoteAddr().String()

	if host, _, err := net.SplitHostPort(addr); err == nil {
		return host
	}

	return addr
}

// hostFrom is what the player typed to get here, for the hint in an error. The
// client sends it and may not, in which case the hint is generic.
func hostFrom(sess ssh.Session) string {
	if host := sess.LocalAddr().String(); host != "" {
		return host
	}

	return "this-server"
}

// clientOf is the client's version string, which is worth having in the log:
// a terminal that draws nothing is usually a client nobody expected.
func clientOf(sess ssh.Session) string {
	if v := sess.Context().ClientVersion(); v != "" {
		return v
	}

	return "unknown"
}

// store is where players and their games are kept.
func (s *Server) store() store.Store { return s.cfg.Store }
