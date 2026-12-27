// Package qserver serves adventures over SSH.
//
// A player connects, is given a screen, and plays whatever the catalogue holds
// on their own terminal. The interpreter is internal/vm, the screen is
// internal/screen and the adventures are the same .qdb files qrun plays: this
// package is the part that makes one of those happen per connection.
//
// # Why the SSH server is its own
//
// Because the accounts are the game's. A player here has a name, a password
// and an address to send a new one to, and none of that is a Unix account:
// playing does not mean having a shell on the machine, and signing up does not
// mean telephoning anybody. The handshake accepts everyone and the sign-in is
// the first thing the screen asks — see internal/qserver/tui.
//
// That is a decision and it has a cost: anybody who can reach the port gets as
// far as a sign-in screen. What it buys is the only arrangement in which a new
// player can start playing, which is the point of a server.
//
// # One program per session
//
// A session runs exactly one Bubble Tea program, for its whole life, and the
// menu and the adventures are drawn inside it. Not for tidiness: the input
// reader underneath Bubble Tea cannot be cancelled on something that is not a
// file — an ssh.Session is not — so a second program on one session inherits a
// goroutine parked in Read, which eats the next keystroke. Two programs in
// sequence lose a key per transition and park a goroutine each time.
package qserver

import (
	"context"
	"errors"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gliderlabs/ssh"
	"github.com/jorgefuertes/QDAAD/internal/catalogue"
	"github.com/jorgefuertes/QDAAD/internal/qserver/store"
	"github.com/jorgefuertes/QDAAD/internal/util"
	"github.com/jorgefuertes/QDAAD/internal/version"
)

// Config is what a server is told, all of it from the command line.
type Config struct {
	// Listen is the address to listen on.
	Listen string
	// HostKey is the file holding the server's own identity, made on the first
	// start if it is not there.
	HostKey string
	// Catalogue is the adventures, already scanned.
	Catalogue *catalogue.Catalogue
	// Store is who plays here and where they had got to.
	Store store.Store

	// MaxSessions is how many players at once, and MaxPerHost how many of them
	// may come from one address.
	MaxSessions int
	MaxPerHost  int
	// IdleTimeout is how long a connection may say nothing before it is closed.
	//
	// Generous on purpose. An adventure waiting at its prompt is idle as far as
	// SSH is concerned, and that is the normal state of a conversational: a
	// player reading a long description says nothing for minutes. Anything
	// short here would throw out the people who are paying attention.
	IdleTimeout time.Duration
	// Images is how pictures are drawn, where the operator said rather than
	// leaving it to what the terminal answers. See Images.
	Images Images

	// Log is where the server says what it is doing. See internal/qserver's
	// own rule about what never goes in it.
	Log Logger
}

// Logger is the part of a logger this uses, so that a test can hold what was
// said and the command can pass pkg/log.
type Logger interface {
	Info(format string, args ...any)
	Warning(format string, args ...any)
	Error(format string, args ...any)
	Debug(format string, args ...any)
}

// Server is the listener and everything one session needs.
type Server struct {
	cfg    Config
	ssh    *ssh.Server
	signer ssh.Signer

	// addr is where it ended up listening, which is not always what it was
	// asked for: port nought means "any", and a test that wants to connect has
	// to be told which one it got.
	//
	// A string in an atomic rather than the listener itself, because the
	// listener is written by ListenAndServe and read by whoever wants the
	// address, and net.TCPListener.Addr reads fields of its own that the race
	// detector counts too.
	addr atomic.Pointer[string]

	// seats is one slot per player who may be playing. Taken when a session
	// starts and given back when it ends; a full server turns people away with
	// a sentence rather than by hanging.
	seats chan struct{}

	// perHost counts the sessions each address has, so that one client cannot
	// take every seat.
	mu      sync.Mutex
	perHost map[string]int

	// sessions is every screen that is up, so that a shutdown can tell them
	// all at once.
	sessions map[*conn]struct{}

	// going is closed when the server is shutting down, which every session
	// selects on: a restart that costs nobody their game is the whole reason
	// the autosave exists.
	going     chan struct{}
	goingOnce sync.Once
}

// New builds a server, making its host key if there is not one.
func New(cfg Config) (*Server, error) {
	if cfg.Catalogue == nil {
		return nil, errors.New("a server with no adventures has nothing to serve")
	}

	if cfg.Store == nil {
		return nil, errors.New("a server with nowhere to keep a game cannot have players")
	}

	signer, made, err := HostKey(cfg.HostKey)
	if err != nil {
		return nil, err
	}

	s := &Server{
		cfg:      cfg,
		signer:   signer,
		seats:    make(chan struct{}, max(cfg.MaxSessions, 1)),
		perHost:  map[string]int{},
		sessions: map[*conn]struct{}{},
		going:    make(chan struct{}),
	}

	// The fingerprint, every time, and loudly the first time. It is what a
	// player checks, and a key nobody ever saw the fingerprint of is a key
	// whose replacement will one day look exactly like somebody listening in.
	if made {
		cfg.Log.Info("a new host key was made: %s", cfg.HostKey)
		cfg.Log.Info("its fingerprint is %s — this is what players will be asked to trust",
			Fingerprint(signer))
	} else {
		cfg.Log.Info("host key %s, fingerprint %s", cfg.HostKey, Fingerprint(signer))
	}

	if looseHostKey(cfg.HostKey) {
		cfg.Log.Warning("%s can be read by somebody other than its owner, "+
			"which is a server somebody else can pretend to be: chmod 600 it", cfg.HostKey)
	}

	s.ssh = &ssh.Server{
		Addr:        cfg.Listen,
		Handler:     s.handle,
		HostSigners: []ssh.Signer{signer},
		Version:     "QDAAD-" + version.Version,
		IdleTimeout: cfg.IdleTimeout,
		// No absolute timeout. A player who has been in one adventure for
		// three hours is the best outcome this has.
		MaxTimeout: 0,

		// Everyone is let in, and the game asks who they are. Written out
		// rather than left to the default so that it reads as a decision: no
		// PasswordHandler, no PublicKeyHandler and no keyboard-interactive
		// means the "none" method succeeds. See the package comment.
		PasswordHandler:            nil,
		PublicKeyHandler:           nil,
		KeyboardInteractiveHandler: nil,

		// And nothing else is served. gliderlabs denies all of these by
		// default; they are here because a default that is relied on and not
		// written down is a default somebody changes.
		LocalPortForwardingCallback:   func(ssh.Context, string, uint32) bool { return false },
		ReversePortForwardingCallback: func(ssh.Context, string, uint32) bool { return false },
		SubsystemHandlers:             map[string]ssh.SubsystemHandler{},
	}

	return s, nil
}

// Addr is where the server is listening, which a test needs when it asked for
// port nought.
func (s *Server) Addr() string {
	if addr := s.addr.Load(); addr != nil {
		return *addr
	}

	return s.cfg.Listen
}

// ListenAndServe serves until the context is cancelled.
func (s *Server) ListenAndServe(ctx context.Context) error {
	listener, err := net.Listen("tcp", s.cfg.Listen)
	if err != nil {
		return err
	}

	addr := listener.Addr().String()
	s.addr.Store(&addr)

	s.cfg.Log.Info("listening on %s with %s, %s",
		addr,
		util.Plural(s.cfg.Catalogue.Len(), "adventure"),
		util.Plural(cap(s.seats), "seat"))

	done := make(chan error, 1)
	go func() { done <- s.ssh.Serve(listener) }()

	select {
	case err := <-done:
		if errors.Is(err, ssh.ErrServerClosed) {
			return nil
		}

		return err

	case <-ctx.Done():
		return s.shutdown()
	}
}

// shutdown stops taking connections, tells the sessions, and waits a while for
// them to finish.
func (s *Server) shutdown() error {
	s.cfg.Log.Info("going down: no new connections, and the games that are up are being saved")

	// The sessions are told first, so that each can save a last position and
	// say so to its player while the listener is being closed.
	s.goingOnce.Do(func() { close(s.going) })

	grace, cancel := context.WithTimeout(context.WithoutCancel(context.Background()), shutdownGrace)
	defer cancel()

	if err := s.ssh.Shutdown(grace); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return err
	}

	// Whatever is still up after the grace period is taken down, because a
	// server that will not stop is worse than a session that ends abruptly —
	// and the position was saved before any of this.
	s.stopSessions()

	return s.ssh.Close()
}

// shutdownGrace is how long a going server waits for the games that are up.
//
// Long enough for a player mid-turn to read a line and for the last autosave
// to reach the disk; short enough that nobody restarting a service wonders
// whether it is stuck. A position is already saved when this starts, so what
// the wait buys is manners rather than data.
const shutdownGrace = 5 * time.Second

func (s *Server) stopSessions() {
	s.mu.Lock()
	open := make([]*conn, 0, len(s.sessions))

	for sess := range s.sessions {
		open = append(open, sess)
	}

	s.mu.Unlock()

	for _, sess := range open {
		sess.stop()
	}
}
