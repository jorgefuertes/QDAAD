package qserver

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/gliderlabs/ssh"
	"github.com/jorgefuertes/QDAAD/internal/catalogue"
	"github.com/jorgefuertes/QDAAD/internal/definitions/arch"
	"github.com/jorgefuertes/QDAAD/internal/pack"
	"github.com/jorgefuertes/QDAAD/internal/qserver/store"
	"github.com/jorgefuertes/QDAAD/internal/screen"
	"github.com/stretchr/testify/require"
	gossh "golang.org/x/crypto/ssh"
)

// recorder is a Logger that keeps what was said, so that a test can hold the
// server to what it reported as well as to what it did.
type recorder struct {
	mu    sync.Mutex
	lines []string
}

func (r *recorder) say(level, format string, args ...any) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.lines = append(r.lines, level+" "+fmt.Sprintf(format, args...))
}

func (r *recorder) Debug(format string, args ...any)   { r.say("DEBUG", format, args...) }
func (r *recorder) Info(format string, args ...any)    { r.say("INFO", format, args...) }
func (r *recorder) Warning(format string, args ...any) { r.say("WARN", format, args...) }
func (r *recorder) Error(format string, args ...any)   { r.say("ERROR", format, args...) }

func (r *recorder) all() string {
	r.mu.Lock()
	defer r.mu.Unlock()

	return strings.Join(r.lines, "\n")
}

// A host key is made once and read back every time after.
//
// The fingerprint is the thing a player is asked to trust, so a key that was
// silently replaced on a restart would look to every one of them exactly like
// somebody sitting in the middle.
func TestAHostKeyIsMadeOnceAndReadBack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state", "host_ed25519")

	first, made, err := HostKey(path)
	require.NoError(t, err)
	require.True(t, made, "the first call should have made one")

	// 0600, because a key the whole machine can read is a server anybody on
	// the machine can pretend to be. And the directory 0700, because the
	// database of who plays here goes in it.
	info, err := os.Stat(path)
	require.NoError(t, err)
	require.Equal(t, hostKeyPerm, info.Mode().Perm())
	require.False(t, looseHostKey(path))

	dir, err := os.Stat(filepath.Dir(path))
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o700), dir.Mode().Perm())

	again, made, err := HostKey(path)
	require.NoError(t, err)
	require.False(t, made, "the second call should have read the first one")
	require.Equal(t, Fingerprint(first), Fingerprint(again))

	// ed25519, and in a PEM that ssh-keygen reads: a person checking the
	// fingerprint should be able to do it with the tool they already have.
	require.Equal(t, "ssh-ed25519", first.PublicKey().Type())

	body, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Contains(t, string(body), "OPENSSH PRIVATE KEY")

	_, err = gossh.ParsePrivateKey(body)
	require.NoError(t, err)
}

// A file that is not a key says so rather than being served as one.
func TestAHostKeyFileThatIsNotOne(t *testing.T) {
	path := filepath.Join(t.TempDir(), "host_ed25519")
	require.NoError(t, os.WriteFile(path, []byte("not a key"), 0o600))

	_, _, err := HostKey(path)
	require.ErrorContains(t, err, path)
}

// A key anybody can read is reported and not refused: it is a thing to fix,
// and leaving players without a server is not the way to make somebody fix it.
func TestAHostKeyAnybodyCanReadIsReported(t *testing.T) {
	path := filepath.Join(t.TempDir(), "host_ed25519")

	_, _, err := HostKey(path)
	require.NoError(t, err)
	require.NoError(t, os.Chmod(path, 0o644))

	require.True(t, looseHostKey(path))

	_, _, err = HostKey(path)
	require.NoError(t, err, "a loose key is still a key")
}

// A client that asks for a pty with no terminal behind it asks for one of
// nought by nought, and taken at face value that is a session which shows the
// "make the window bigger" warning for ever: too small to draw in, so the
// adventure never starts and nothing is coming to resize it.
func TestAWindowOfNothingGetsAScreenAnyway(t *testing.T) {
	for _, c := range []struct {
		window        ssh.Window
		width, height int
	}{
		{ssh.Window{Width: 0, Height: 0}, screen.MinWidth, screen.MinHeight},
		{ssh.Window{Width: 120, Height: 0}, screen.MinWidth, screen.MinHeight},
		{ssh.Window{Width: -1, Height: 40}, screen.MinWidth, screen.MinHeight},
		{ssh.Window{Width: 120, Height: 40}, 120, 40},
	} {
		width, height := windowOf(ssh.Pty{Window: c.window})

		require.Equal(t, c.width, width, "%+v", c.window)
		require.Equal(t, c.height, height, "%+v", c.window)
	}
}

// A player's terminal has the colour it says it has, and never NoTTY.
//
// This is the test for the bug that drew every adventure without a single one
// of its drawings. colorprofile.Detect asks for a file descriptor to decide
// whether there is a terminal; an ssh.Session has none, so it answered NoTTY
// for every player on every terminal. Bubble Tea then picks how to draw images
// from that profile and every way of drawing one needs colour — kitty graphics
// is refused below ANSI256 and half blocks are two coloured blocks — so the
// text arrived and the pictures did not.
//
// Measured against a real client afterwards: without this, a game sent 4,767
// bytes and no image of any kind; with it, 16,339 bytes with 588 half blocks
// and 321 RGB colours in them.
func TestAPlayersTerminalHasTheColourItSaysItHas(t *testing.T) {
	for _, c := range []struct {
		term string
		env  []string
		want colorprofile.Profile
	}{
		// What a modern terminal announces, and what every one of these used
		// to come out as.
		{term: "xterm-ghostty", want: colorprofile.TrueColor},
		{term: "xterm-kitty", want: colorprofile.TrueColor},
		{term: "xterm-256color", want: colorprofile.ANSI256},

		// A name neither source knows. A client that asked for a pty and
		// named a terminal is a terminal, and the floor is better than no
		// colour at all.
		{term: "something-nobody-has-heard-of", want: colorprofile.ANSI256},
		{term: "xterm", want: colorprofile.ANSI256},

		// And the two that are taken at their word.
		{term: "dumb", want: colorprofile.NoTTY},
		{term: "", want: colorprofile.NoTTY},

		// COLORTERM, where a client is configured to send it, is believed
		// over the terminal's name.
		{term: "xterm", env: []string{"COLORTERM=truecolor"}, want: colorprofile.TrueColor},
	} {
		got := colourOf(append(c.env, "TERM="+c.term), c.term)

		require.Equal(t, c.want, got, "TERM=%q %v", c.term, c.env)

		// The claim that matters, said as itself: anything that named a
		// terminal gets enough colour for an image protocol to be chosen.
		if c.term != "" && c.term != "dumb" {
			require.GreaterOrEqual(t, got, colorprofile.ANSI256,
				"TERM=%q would be drawn with no pictures", c.term)
		}
	}
}

// The environment a program is given is the client's, with the terminal it
// named in its pty request put in by hand.
//
// OpenSSH sends no variables unless both ends are configured to, so Environ is
// usually empty and TERM arrives in the pty request instead. Without this
// every player would be drawn for whatever a service manager exported, which
// in a daemon is nothing at all.
func TestTheEnvironmentIsTheClientsOwn(t *testing.T) {
	require.Equal(t,
		[]string{"LANG=es_ES.UTF-8", "TERM=xterm-ghostty"},
		environOf(fakeSession{environ: []string{"LANG=es_ES.UTF-8"}},
			ssh.Pty{Term: "xterm-ghostty"}))
}

// fakeSession is an ssh.Session with nothing in it but an environment, for the
// one test that needs one.
type fakeSession struct {
	ssh.Session

	environ []string
}

func (f fakeSession) Environ() []string { return f.environ }

// An operator can say how pictures are drawn, for when asking the terminal
// does not get an answer.
//
// The fall back when it does not is half blocks, and half blocks cannot draw
// the little pictures a text prints in the middle of a sentence: each of those
// is one cell, and a cell of half blocks is two coloured squares. A room
// survives it and a key does not, so a player sees "Puedes ver Una botella ▫▫"
// where the box should be a bottle.
func TestAnOperatorCanSayHowPicturesAreDrawn(t *testing.T) {
	for _, c := range []struct {
		names []string
		want  Images
	}{
		{[]string{"", "auto", "AUTO", " auto "}, ImagesAuto},
		{[]string{"kitty", "Kitty"}, ImagesKitty},
		{[]string{"iterm", "iterm2", "iTerm2"}, ImagesITerm2},
		{[]string{"sixel"}, ImagesSixel},
		{[]string{"half", "half-blocks", "halfblocks", "blocks"}, ImagesHalfBlocks},
	} {
		for _, name := range c.names {
			got, err := ParseImages(name)

			require.NoError(t, err, "%q", name)
			require.Equal(t, c.want, got, "%q", name)
		}
	}

	_, err := ParseImages("png")
	require.ErrorContains(t, err, "auto, kitty, iterm2, sixel or half-blocks")

	// Auto says nothing, which is what leaves Bubble Tea to ask the terminal.
	// Everything else says what it is, and that is what an operator whose
	// players lose their glyphs is paying for.
	_, said := ImagesAuto.protocol()
	require.False(t, said)

	for _, c := range []struct {
		images Images
		want   tea.ImageProtocol
	}{
		{ImagesKitty, tea.ImageProtocolKitty},
		{ImagesITerm2, tea.ImageProtocolITerm2},
		{ImagesSixel, tea.ImageProtocolSixel},
		{ImagesHalfBlocks, tea.ImageProtocolHalfBlocks},
	} {
		protocol, said := c.images.protocol()

		require.True(t, said, "%v", c.images)
		require.Equal(t, c.want, protocol)

		// And none of them is the fall back, which is the whole point: a
		// protocol that was named is a protocol that is used.
		if c.images != ImagesHalfBlocks {
			require.NotEqual(t, tea.ImageProtocolHalfBlocks, protocol)
		}
	}
}

// resized remembers what it was told, for the forwarding test.
type resized struct {
	mu   sync.Mutex
	last [2]int
	n    int
}

func (r *resized) Resize(width, height int) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.last = [2]int{width, height}
	r.n++
}

// The client's window-change requests reach the screen, because on a
// connection there is no SIGWINCH to notice them.
func TestAWindowChangeReachesTheScreen(t *testing.T) {
	windows := make(chan ssh.Window, 3)
	windows <- ssh.Window{Width: 80, Height: 25}
	windows <- ssh.Window{Width: 120, Height: 40}
	close(windows)

	var to resized
	forwardWindowSize(windows, &to)

	require.Equal(t, 2, to.n)
	require.Equal(t, [2]int{120, 40}, to.last)
}

// A player leaving is not a fault, and every session ends that way: the
// program's context is the SSH session's, so a disconnection cancels it and
// Run comes back with ErrProgramKilled. Logged as an error, every player who
// closed their window would look like something going wrong.
func TestAPlayerLeavingIsNotAnError(t *testing.T) {
	for _, err := range []error{
		tea.ErrProgramKilled,
		tea.ErrInterrupted,
		context.Canceled,
		io.EOF,
		fmt.Errorf("wrapped: %w", tea.ErrProgramKilled),
	} {
		require.True(t, wentAway(err), "%v is a player leaving", err)
	}

	for _, err := range []error{
		errors.New("the database will not open"),
		tea.ErrProgramPanic,
	} {
		require.False(t, wentAway(err), "%v is something going wrong", err)
	}
}

// A server with no adventures is refused rather than started, because a player
// who got in would be shown an empty menu and told nothing.
func TestAServerWithNothingToServe(t *testing.T) {
	_, err := New(Config{
		HostKey: filepath.Join(t.TempDir(), "k"),
		Store:   newStore(t),
		Log:     &recorder{},
	})

	require.ErrorContains(t, err, "nothing to serve")

	// And one with nowhere to keep a game cannot have players at all.
	_, err = New(Config{
		HostKey:   filepath.Join(t.TempDir(), "k2"),
		Catalogue: oneAdventure(t),
		Log:       &recorder{},
	})

	require.ErrorContains(t, err, "nowhere to keep a game")
}

// newStore is a database of its own for one test.
func newStore(t *testing.T) store.Store {
	t.Helper()

	s, err := store.Open(filepath.Join(t.TempDir(), "qserver.db"))
	require.NoError(t, err)

	t.Cleanup(func() { require.NoError(t, s.Close()) })

	return s
}

// The server says what it is and what it is serving, including the fingerprint
// of the key it just made.
func TestWhatAServerSaysWhenItStarts(t *testing.T) {
	log := &recorder{}
	dir := t.TempDir()

	server, err := New(Config{
		Listen:      "127.0.0.1:0",
		HostKey:     filepath.Join(dir, "host_ed25519"),
		Catalogue:   oneAdventure(t),
		Store:       newStore(t),
		MaxSessions: 4,
		Log:         log,
	})
	require.NoError(t, err)

	require.Contains(t, log.all(), "a new host key was made")
	require.Contains(t, log.all(), "SHA256:")

	ctx, cancel := context.WithCancel(t.Context())

	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe(ctx) }()

	// Up before anything is asserted about it: the address is only known once
	// the listener exists.
	waitFor(t, func() bool { return server.Addr() != "127.0.0.1:0" })

	require.Contains(t, log.all(), "2 adventures, 4 seats",
		"two adventures and four seats, in words that read")

	cancel()

	select {
	case err := <-done:
		require.NoError(t, err, "a server told to stop has not failed")
	case <-time.After(10 * time.Second):
		t.Fatal("the server did not come down")
	}

	require.Contains(t, log.all(), "going down")
}

// A real client connects, is drawn to, and its keystroke arrives.
//
// The whole bridge in one test, because the bridge is the thing that cannot be
// checked in pieces: a screen that draws, a terminal size that arrives, a key
// that reaches the adventure's goroutine, and a session that ends when the
// client hangs up. x/crypto/ssh is the client, so no ssh binary is needed and
// nothing listens outside the test.
func TestAClientIsDrawnToAndItsKeyArrives(t *testing.T) {
	log := &recorder{}

	server, err := New(Config{
		Listen:      "127.0.0.1:0",
		HostKey:     filepath.Join(t.TempDir(), "host_ed25519"),
		Catalogue:   oneAdventure(t),
		Store:       newStore(t),
		MaxSessions: 4,
		MaxPerHost:  4,
		Log:         log,
	})
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	served := make(chan error, 1)
	go func() { served <- server.ListenAndServe(ctx) }()

	waitFor(t, func() bool { return server.Addr() != "127.0.0.1:0" })

	client, err := gossh.Dial("tcp", server.Addr(), &gossh.ClientConfig{
		User: "queru",
		// Nothing is checked here because nothing was set: the handshake lets
		// everybody in and the game asks who they are.
		HostKeyCallback: gossh.InsecureIgnoreHostKey(), //nolint:gosec // the test is the man in the middle
		Timeout:         10 * time.Second,
	})
	require.NoError(t, err)

	defer func() { _ = client.Close() }()

	sess, err := client.NewSession()
	require.NoError(t, err)

	out, err := sess.StdoutPipe()
	require.NoError(t, err)

	in, err := sess.StdinPipe()
	require.NoError(t, err)

	// A terminal of a size nobody would pick, so that what comes back can only
	// have come from here.
	const (
		width  = 96
		height = 31
	)

	require.NoError(t, sess.RequestPty("xterm-256color", height, width, gossh.TerminalModes{}))
	require.NoError(t, sess.Shell())

	// The language is the first thing asked, always: it is the language of the
	// screens and not only of the games. This catalogue holds Spanish, so
	// English is on the list and refused.
	require.Eventually(t, func() bool {
		return strings.Contains(readSoFar(out), "Idioma / Language")
	}, 15*time.Second, 50*time.Millisecond, "the language was never asked: %s", readSoFar(out))

	time.Sleep(300 * time.Millisecond)

	_, err = in.Write([]byte("\r"))
	require.NoError(t, err)

	// And then who the player is.
	require.Eventually(t, func() bool {
		return strings.Contains(readSoFar(out), "Registrarse")
	}, 15*time.Second, 50*time.Millisecond, "the sign-in never arrived: %s", readSoFar(out))

	require.Contains(t, readSoFar(out), "QDAAD")

	// Sign up, which is what a new player does, and which proves the keyboard
	// reaches the goroutine the menu is running on.
	//
	// The list is driven with the arrows and the form with lines, so the keys
	// are sent as they are pressed: down and enter to take the second row, then
	// a line each for the name, the password twice and the email nobody gave.
	// A digit would do for the row as well, but the arrows are the way it is
	// meant to be driven and so the way it is tested.
	for _, keys := range []string{
		"\x1b[B", "\r", "Queru\r", "ábrete-sésamo\r", "ábrete-sésamo\r", "\r",
	} {
		time.Sleep(300 * time.Millisecond)

		_, err = in.Write([]byte(keys))
		require.NoError(t, err)
	}

	require.Eventually(t, func() bool {
		return strings.Contains(log.all(), "signed in as Queru")
	}, 20*time.Second, 50*time.Millisecond, "the sign-up never went through: %s", readSoFar(out))

	// What was typed as a password is not in what was drawn.
	require.NotContains(t, readSoFar(out), "ábrete-sésamo")

	require.Contains(t, log.all(), "connected on a xterm-256color of 96x31")

	// The machine menu is up, because there are two editions and the window
	// fits both: that is what the player is asked next.
	require.Eventually(t, func() bool {
		return strings.Contains(readSoFar(out), "ZX plus3")
	}, 15*time.Second, 50*time.Millisecond, "the machines were never offered: %s", readSoFar(out))

	// And the player leaves from it with Ctrl+C, which ends the session.
	//
	// This catalogue holds one work, so the machines are the first question
	// there is and there is nothing behind them: escape and Ctrl+C both mean
	// leaving here. Ctrl+C is the one sent because it is the longer path —
	// through the model's interrupt, the key channel and the menu's escape —
	// and the only one that cannot be tested anywhere but over a real
	// connection.
	_, err = in.Write([]byte{0x03})
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		return strings.Contains(log.all(), "left")
	}, 15*time.Second, 50*time.Millisecond, "the session never ended")

	// Nothing about it was a fault: a player leaving is how every session ends.
	require.NotContains(t, log.all(), "ERROR")

	cancel()

	select {
	case err := <-served:
		require.NoError(t, err)
	case <-time.After(15 * time.Second):
		t.Fatal("the server did not come down")
	}
}

// readSoFar takes whatever is waiting on a pipe without blocking on more.
//
// A drawn screen arrives in pieces and there is no end to wait for, so the
// test reads what is there and asks again. The reader is drained on its own
// goroutine so that a program still drawing cannot block on a full pipe.
func readSoFar(from io.Reader) string {
	readers.mu.Lock()
	defer readers.mu.Unlock()

	if readers.of == nil {
		readers.of = map[io.Reader]*strings.Builder{}
	}

	got := readers.of[from]
	if got == nil {
		got = &strings.Builder{}
		readers.of[from] = got

		go func() {
			buf := make([]byte, 4096)

			for {
				n, err := from.Read(buf)

				readers.mu.Lock()
				got.Write(buf[:n])
				readers.mu.Unlock()

				if err != nil {
					return
				}
			}
		}()
	}

	return got.String()
}

var readers struct {
	mu sync.Mutex
	of map[io.Reader]*strings.Builder
}

// oneAdventure is a catalogue of one work on two machines, headers only:
// nothing in here will play, because the bodies are not databases.
//
// Two machines rather than one on purpose. With a single edition that fits the
// window there is nothing to ask, so the menu would go straight to opening a
// file that is not an adventure — and a test that walks a menu needs a menu.
func oneAdventure(t *testing.T) *catalogue.Catalogue {
	t.Helper()

	dir := t.TempDir()

	for i, machine := range []struct {
		arch arch.Machine
		sub  string
	}{
		{arch.ZX, "plus3"},
		{arch.AMIGA, ""},
	} {
		release := pack.NewRelease(pack.File{Name: "a.qrun", Body: []byte("not a database")})

		file, err := pack.QDB(release, "a", pack.QDBAbout{
			Work: "la-aventura-original", Title: "La Aventura Original I: La Búsqueda",
			Part: 1, Parts: 1, Machine: machine.arch, HasMachine: true, Subtarget: machine.sub,
		})
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(
			filepath.Join(dir, fmt.Sprintf("%d.qdb", i)), file, 0o600))
	}

	cat, problems, err := catalogue.Scan(dir, 0)
	require.NoError(t, err)
	require.Empty(t, problems)

	return cat
}

// waitFor polls until something is true, for the things a listener does on its
// own goroutine and does not announce.
func waitFor(t *testing.T, done func() bool) {
	t.Helper()

	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if done() {
			return
		}

		time.Sleep(10 * time.Millisecond)
	}

	t.Fatal("waited ten seconds and it never happened")
}
