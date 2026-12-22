package authservice

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"strings"

	"golang.org/x/crypto/argon2"
)

func randomBytes(n int) []byte {
	b := make([]byte, n)
	rand.Read(b)
	return b
}

const hashPrefix = "$argon2id$v=19$m=65536,t=2,p=1$"

func (s *Service) hash(ctx context.Context, password string, salt []byte) (string, error) {
	// Each Argon2id calculation uses 64 MiB.
	select {
	case s.hashSlots <- struct{}{}:
		defer func() { <-s.hashSlots }()
	case <-ctx.Done():
		return "", ctx.Err()
	}
	key := argon2.IDKey([]byte(password), salt, 2, 64*1024, 1, 32)
	return hashPrefix + base64.RawStdEncoding.EncodeToString(salt) + "$" + base64.RawStdEncoding.EncodeToString(key), nil
}

func (s *Service) matches(ctx context.Context, password, stored string) (bool, error) {
	rest, _ := strings.CutPrefix(stored, hashPrefix)
	encoded, _, _ := strings.Cut(rest, "$")
	salt, err := base64.RawStdEncoding.DecodeString(encoded)
	if err != nil || len(salt) != 16 {
		// Perform the same expensive operation for unknown accounts.
		salt = make([]byte, 16)
	}
	actual, err := s.hash(ctx, password, salt)
	if err != nil {
		return false, err
	}
	return subtle.ConstantTimeCompare([]byte(actual), []byte(stored)) == 1, nil
}
