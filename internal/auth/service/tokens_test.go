package authservice

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestRejectInvalidJWTBeforeDatabaseLookup(t *testing.T) {
	key := randomBytes(32)
	s := New(nil, key)
	for _, tc := range []struct {
		name   string
		method jwt.SigningMethod
		key    []byte
		exp    *jwt.NumericDate
	}{
		{"expired", jwt.SigningMethodHS256, key, jwt.NewNumericDate(time.Now().Add(-time.Minute))},
		{"no expiration", jwt.SigningMethodHS256, key, nil},
		{"wrong signature", jwt.SigningMethodHS256, randomBytes(32), jwt.NewNumericDate(time.Now().Add(time.Minute))},
		{"wrong algorithm", jwt.SigningMethodHS512, key, jwt.NewNumericDate(time.Now().Add(time.Minute))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			claims := accessClaims{SessionID: "session", RegisteredClaims: jwt.RegisteredClaims{
				Issuer: issuer, Audience: jwt.ClaimStrings{audience}, Subject: "1",
				IssuedAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)), ExpiresAt: tc.exp,
			}}
			token, err := jwt.NewWithClaims(tc.method, claims).SignedString(tc.key)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.Verify(t.Context(), token); err != ErrUnauthorized {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
