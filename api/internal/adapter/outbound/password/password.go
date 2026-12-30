// Package password hashes passwords with argon2id.
package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Argon2 is a service.PasswordHasher. Its settings follow the OWASP advice:
// 19 MiB of memory, 2 passes, 1 thread.
type Argon2 struct{ slots chan struct{} }

const (
	memory  = 19 * 1024
	passes  = 2
	threads = 1
	keyLen  = 32
)

// New returns an Argon2 that works on at most four passwords at a time, so
// many logins at once cannot use up the memory.
func New() *Argon2 { return &Argon2{slots: make(chan struct{}, 4)} }

func (a *Argon2) key(password string, salt []byte, m, t uint32, p uint8) []byte {
	a.slots <- struct{}{}
	defer func() { <-a.slots }()
	return argon2.IDKey([]byte(password), salt, t, m, p, keyLen)
}

// Hash implements service.PasswordHasher.
func (a *Argon2) Hash(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	b64 := base64.RawStdEncoding.EncodeToString
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, memory, passes, threads, b64(salt),
		b64(a.key(password, salt, memory, passes, threads))), nil
}

// Verify implements service.PasswordHasher.
func (a *Argon2) Verify(hash, password string) bool {
	parts := strings.Split(hash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}
	var m, t uint32
	var p uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil || t == 0 || p == 0 {
		return false
	}
	salt, err1 := base64.RawStdEncoding.DecodeString(parts[4])
	want, err2 := base64.RawStdEncoding.DecodeString(parts[5])
	if err1 != nil || err2 != nil {
		return false
	}
	return subtle.ConstantTimeCompare(a.key(password, salt, m, t, p), want) == 1
}
