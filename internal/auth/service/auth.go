package authservice

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	ErrInvalid      = errors.New("invalid request")
	ErrConflict     = errors.New("email already registered")
	ErrUnauthorized = errors.New("unauthorized")
)

type Store interface {
	CreateUser(context.Context, string, string) (int64, error)
	Credentials(context.Context, string) (int64, string, error)
	CreateSession(context.Context, string, int64, []byte, time.Time) error
	Rotate(context.Context, []byte, []byte) (string, int64, error)
	Active(context.Context, string, int64) (bool, error)
	DeleteSession(context.Context, []byte) error
}

type Service struct {
	db        Store
	secret    []byte
	hashSlots chan struct{}
}

func New(db Store, secret []byte) *Service {
	return &Service{db: db, secret: secret, hashSlots: make(chan struct{}, 4)}
}

func normalize(email, password string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || len(email) > 255 || utf8.RuneCountInString(password) < 8 || len(password) > 1024 {
		return "", ErrInvalid
	}
	return email, nil
}

func (s *Service) Register(ctx context.Context, email, password string) (int64, error) {
	email, err := normalize(email, password)
	if err != nil {
		return 0, err
	}
	hash, err := s.hash(ctx, password, randomBytes(16))
	if err != nil {
		return 0, err
	}
	id, err := s.db.CreateUser(ctx, email, hash)
	if err != nil {
		return 0, err
	}
	if id == 0 {
		return 0, ErrConflict
	}
	return id, nil
}

func (s *Service) Login(ctx context.Context, email, password string) (Tokens, error) {
	email, err := normalize(email, password)
	if err != nil {
		return Tokens{}, err
	}
	userID, stored, err := s.db.Credentials(ctx, email)
	if err != nil {
		return Tokens{}, err
	}
	ok, err := s.matches(ctx, password, stored)
	if err != nil {
		return Tokens{}, err
	}
	if !ok || userID == 0 {
		return Tokens{}, ErrUnauthorized
	}
	sid := randomToken()
	refresh := randomToken()
	err = s.db.CreateSession(ctx, sid, userID, digest(refresh), time.Now().Add(sessionTTL))
	if err != nil {
		return Tokens{}, err
	}
	return s.issue(userID, sid, refresh)
}

func (s *Service) Refresh(ctx context.Context, token string) (Tokens, error) {
	if token == "" {
		return Tokens{}, ErrInvalid
	}
	refresh := randomToken()
	sid, userID, err := s.db.Rotate(ctx, digest(token), digest(refresh))
	if err != nil {
		return Tokens{}, err
	}
	if userID == 0 {
		return Tokens{}, ErrUnauthorized
	}
	return s.issue(userID, sid, refresh)
}

func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return ErrInvalid
	}
	return s.db.DeleteSession(ctx, digest(token))
}
