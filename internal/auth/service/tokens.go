package authservice

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	sessionTTL = 30 * 24 * time.Hour
	issuer     = "habr-killer/auth"
	audience   = "habr-killer"
	accessTTL  = 15 * time.Minute
)

type Tokens struct {
	Access    string `json:"access_token"`
	Refresh   string `json:"refresh_token"`
	Type      string `json:"token_type"`
	ExpiresIn int64  `json:"expires_in"`
}

type accessClaims struct {
	jwt.RegisteredClaims
	SessionID string `json:"sid"`
}

func randomToken() string { return base64.RawURLEncoding.EncodeToString(randomBytes(32)) }

func digest(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func (s *Service) issue(userID int64, sid, refresh string) (Tokens, error) {
	now := time.Now()
	claims := accessClaims{
		SessionID: sid,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Audience:  jwt.ClaimStrings{audience},
			Subject:   strconv.FormatInt(userID, 10),
			ID:        randomToken(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(accessTTL)),
		},
	}
	access, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
	if err != nil {
		return Tokens{}, err
	}
	return Tokens{Access: access, Refresh: refresh, Type: "Bearer", ExpiresIn: int64(accessTTL / time.Second)}, nil
}

func (s *Service) Verify(ctx context.Context, raw string) (int64, error) {
	var claims accessClaims
	token, err := jwt.ParseWithClaims(raw, &claims, func(*jwt.Token) (any, error) { return s.secret, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer(issuer), jwt.WithAudience(audience),
		jwt.WithExpirationRequired(), jwt.WithIssuedAt(), jwt.WithStrictDecoding())
	if err != nil || !token.Valid || claims.SessionID == "" || claims.IssuedAt == nil {
		return 0, ErrUnauthorized
	}
	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || userID <= 0 {
		return 0, ErrUnauthorized
	}
	active, err := s.db.Active(ctx, claims.SessionID, userID)
	if err != nil {
		return 0, err
	}
	if !active {
		return 0, ErrUnauthorized
	}
	return userID, nil
}
