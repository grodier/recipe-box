// Package password hashes and verifies passwords with Argon2id.
package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"runtime"
	"strings"

	"golang.org/x/crypto/argon2"
	"golang.org/x/text/unicode/norm"
)

// ErrInvalidHash is returned when an encoded hash can't be parsed.
var ErrInvalidHash = errors.New("password: invalid hash")

type params struct {
	memory  uint32 // KiB
	time    uint32
	threads uint8
	saltLen uint32
	keyLen  uint32
}

var owaspMinimum = params{
	memory:  19 * 1024,
	time:    2,
	threads: 1,
	saltLen: 16,
	keyLen:  32,
}

// Each Argon2 run allocates its memory parameter (19 MiB), so a burst of
// log-ins could run the server out of memory. A channel with GOMAXPROCS
// places is a semaphore: idKey takes a place before it runs and gives it
// back after, and callers beyond the cap wait for one.
var argon2Slots = make(chan struct{}, runtime.GOMAXPROCS(0))

func idKey(pw, salt []byte, p params, keyLen uint32) []byte {
	argon2Slots <- struct{}{}
	defer func() { <-argon2Slots }()
	return argon2.IDKey(pw, salt, p.time, p.memory, p.threads, keyLen)
}

// Hash returns an encoded Argon2id hash of pw, normalized to Unicode NFKC
// first so that the same password typed on devices that encode accents
// differently hashes the same.
func Hash(pw string) (string, error) {
	return hashWith(norm.NFKC.String(pw), owaspMinimum)
}

func hashWith(pw string, p params) (string, error) {
	salt := make([]byte, p.saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := idKey([]byte(pw), salt, p, p.keyLen)

	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, p.memory, p.time, p.threads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key)), nil
}

// Verify reports whether pw, normalized to Unicode NFKC as Hash does, matches
// encoded. A mismatch returns (false, nil). A malformed hash returns
// ErrInvalidHash.
func Verify(pw, encoded string) (bool, error) {
	pw = norm.NFKC.String(pw)
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return false, ErrInvalidHash
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil {
		return false, ErrInvalidHash
	}
	if version != argon2.Version {
		return false, ErrInvalidHash
	}

	var p params
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &p.memory, &p.time, &p.threads); err != nil {
		return false, ErrInvalidHash
	}
	if p.memory == 0 || p.time == 0 || p.threads == 0 {
		return false, ErrInvalidHash
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, ErrInvalidHash
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(want) == 0 {
		return false, ErrInvalidHash
	}

	got := idKey([]byte(pw), salt, p, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}
