package authhandler

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"

	authservice "github.com/dlgv24/habr-killer/internal/auth/service"
	"github.com/go-chi/chi/v5"
)

type handler struct{ auth *authservice.Service }

func Routes(auth *authservice.Service) http.Handler {
	h := handler{auth}
	r := chi.NewRouter()
	r.Post("/register", h.register)
	r.Post("/login", h.login)
	r.Post("/refresh", h.refresh)
	r.Post("/verify", h.verify)
	r.Post("/logout", h.logout)
	return r
}

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type refreshRequest struct {
	Token string `json:"refresh_token"`
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
	d.DisallowUnknownFields()
	if d.Decode(dst) != nil || d.Decode(new(any)) != io.EOF {
		respond(w, 0, nil, authservice.ErrInvalid)
		return false
	}
	return true
}

func respond(w http.ResponseWriter, status int, data any, err error) {
	w.Header().Set("Cache-Control", "no-store")
	if err != nil {
		switch {
		case errors.Is(err, authservice.ErrInvalid):
			status = http.StatusBadRequest
		case errors.Is(err, authservice.ErrConflict):
			status = http.StatusConflict
		case errors.Is(err, authservice.ErrUnauthorized):
			status = http.StatusUnauthorized
		default:
			log.Printf("auth: %v", err)
			status = http.StatusInternalServerError
		}
		data = map[string]string{"error": http.StatusText(status)}
	}
	if status == http.StatusNoContent {
		w.WriteHeader(status)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h handler) register(w http.ResponseWriter, r *http.Request) {
	var input credentials
	if !decode(w, r, &input) {
		return
	}
	id, err := h.auth.Register(r.Context(), input.Email, input.Password)
	respond(w, http.StatusCreated, map[string]int64{"user_id": id}, err)
}

func (h handler) login(w http.ResponseWriter, r *http.Request) {
	var input credentials
	if !decode(w, r, &input) {
		return
	}
	pair, err := h.auth.Login(r.Context(), input.Email, input.Password)
	respond(w, http.StatusOK, pair, err)
}

func (h handler) refresh(w http.ResponseWriter, r *http.Request) {
	var input refreshRequest
	if !decode(w, r, &input) {
		return
	}
	pair, err := h.auth.Refresh(r.Context(), input.Token)
	respond(w, http.StatusOK, pair, err)
}

func (h handler) logout(w http.ResponseWriter, r *http.Request) {
	var input refreshRequest
	if !decode(w, r, &input) {
		return
	}
	respond(w, http.StatusNoContent, nil, h.auth.Logout(r.Context(), input.Token))
}

func (h handler) verify(w http.ResponseWriter, r *http.Request) {
	fields := strings.Fields(r.Header.Get("Authorization"))
	if len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
		respond(w, 0, nil, authservice.ErrUnauthorized)
		return
	}
	id, err := h.auth.Verify(r.Context(), fields[1])
	respond(w, http.StatusOK, map[string]int64{"user_id": id}, err)
}
