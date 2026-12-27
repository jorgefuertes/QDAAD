package qserver

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	gossh "golang.org/x/crypto/ssh"
)

// The server's own identity, which is the thing an SSH client remembers about
// it and complains about loudly if it changes.
//
// ed25519 because it is what a key made today is: small, fast, no parameters
// to get wrong, and every client written this century takes it. The alternative
// would be RSA for the sake of something very old, and nothing very old is
// going to connect to this.

// hostKeyPerm is what the file may be. A private key the whole machine can read
// is a server anybody on the machine can impersonate.
const hostKeyPerm fs.FileMode = 0o600

// HostKey loads the server's key, making one the first time.
//
// The second result says whether it had to be made, so that a caller can make
// a noise about it: the first start of a server is the one moment its
// fingerprint is worth printing where somebody will read it.
func HostKey(path string) (gossh.Signer, bool, error) {
	body, err := os.ReadFile(path)
	if err == nil {
		signer, err := gossh.ParsePrivateKey(body)
		if err != nil {
			return nil, false, fmt.Errorf("%s: %w", path, err)
		}

		return signer, false, nil
	}

	if !errors.Is(err, fs.ErrNotExist) {
		return nil, false, err
	}

	return makeHostKey(path)
}

// makeHostKey writes a new one, once.
func makeHostKey(path string) (gossh.Signer, bool, error) {
	if dir := filepath.Dir(path); dir != "" {
		// 0700 on the state directory, because what else goes in it is the
		// database of who plays here.
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, false, err
		}
	}

	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, false, err
	}

	// OpenSSH's own PEM, so that ssh-keygen -lf reads the file and a person can
	// check the fingerprint with the tool they already have.
	block, err := gossh.MarshalPrivateKey(private, "")
	if err != nil {
		return nil, false, err
	}

	// O_EXCL, because two servers starting at once on one state directory
	// would otherwise both write and one would be serving a key the other
	// replaced. The loser of that race gets an error and can read the file
	// the winner wrote.
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, hostKeyPerm)
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			signer, _, err := HostKey(path)

			return signer, false, err
		}

		return nil, false, err
	}

	defer func() { _ = file.Close() }()

	if err := pem.Encode(file, block); err != nil {
		return nil, false, err
	}

	signer, err := gossh.NewSignerFromKey(private)
	if err != nil {
		return nil, false, err
	}

	return signer, true, nil
}

// Fingerprint is the key as a person checks it, which is the same string
// ssh-keygen -lf prints and the same one a client shows the first time somebody
// connects.
func Fingerprint(signer gossh.Signer) string {
	return gossh.FingerprintSHA256(signer.PublicKey())
}

// looseHostKey says whether the file is readable by anybody but its owner, for
// the warning. Separate from HostKey because it is advice and not a result.
func looseHostKey(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}

	return info.Mode().Perm()&^hostKeyPerm != 0
}
