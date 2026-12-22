package articlehandler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"

	articlemodel "github.com/dlgv24/habr-killer/internal/article/model"
	articleservice "github.com/dlgv24/habr-killer/internal/article/service"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

type handler struct {
	db   *articlemodel.Store
	auth *articleservice.AuthClient
}

func Routes(db *articlemodel.Store, auth *articleservice.AuthClient) http.Handler {
	h := handler{db: db, auth: auth}
	r := chi.NewRouter()
	r.Get("/articles", h.list)
	r.Get("/articles/{id}", h.get)
	r.Post("/articles", h.authorized(h.publish))
	r.Put("/articles/{id}", h.authorized(h.update))
	r.Delete("/articles/{id}", h.authorized(h.delete))
	return r
}

func (h handler) authorized(next func(http.ResponseWriter, *http.Request, int64)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := h.auth.Author(r.Context(), r.Header.Get("Authorization"))
		if err != nil {
			failure(w, err)
			return
		}
		next(w, r, id)
	}
}

func respond(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func reject(w http.ResponseWriter, status int) {
	respond(w, status, map[string]string{"error": http.StatusText(status)})
}

func failure(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, articleservice.ErrUnauthorized):
		w.Header().Set("WWW-Authenticate", "Bearer")
		reject(w, http.StatusUnauthorized)
	case errors.Is(err, articleservice.ErrAuthUnavailable):
		log.Printf("article: %v", err)
		reject(w, http.StatusServiceUnavailable)
	case errors.Is(err, pgx.ErrNoRows):
		reject(w, http.StatusNotFound)
	default:
		log.Printf("article: %v", err)
		reject(w, http.StatusInternalServerError)
	}
}

func input(w http.ResponseWriter, r *http.Request) (articleservice.Input, bool) {
	var in articleservice.Input
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	err := dec.Decode(&in)
	if err == nil {
		err = dec.Decode(new(any))
		if err == io.EOF && in.Validate() {
			return in, true
		}
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		reject(w, http.StatusRequestEntityTooLarge)
	} else {
		reject(w, http.StatusBadRequest)
	}
	return in, false
}

func positive(w http.ResponseWriter, value string) (int64, bool) {
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil || n < 1 {
		reject(w, http.StatusBadRequest)
		return 0, false
	}
	return n, true
}

func (h handler) publish(w http.ResponseWriter, r *http.Request, authorID int64) {
	in, ok := input(w, r)
	if !ok {
		return
	}
	article, err := h.db.Publish(r.Context(), authorID, in.Title, in.Content)
	if err != nil {
		failure(w, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/articles/%d", article.ID))
	respond(w, http.StatusCreated, article)
}

func (h handler) get(w http.ResponseWriter, r *http.Request) {
	id, ok := positive(w, chi.URLParam(r, "id"))
	if !ok {
		return
	}
	article, err := h.db.Get(r.Context(), id)
	if err != nil {
		failure(w, err)
		return
	}
	respond(w, http.StatusOK, article)
}

func (h handler) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var before int64
	limit := int64(20)
	var ok bool
	if q.Has("before") {
		before, ok = positive(w, q.Get("before"))
		if !ok {
			return
		}
	}
	if q.Has("limit") {
		limit, ok = positive(w, q.Get("limit"))
		if !ok {
			return
		}
		if limit > 100 {
			reject(w, http.StatusBadRequest)
			return
		}
	}
	articles, err := h.db.List(r.Context(), before, int(limit))
	if err != nil {
		failure(w, err)
		return
	}
	respond(w, http.StatusOK, articles)
}

func (h handler) update(w http.ResponseWriter, r *http.Request, authorID int64) {
	id, ok := positive(w, chi.URLParam(r, "id"))
	if !ok {
		return
	}
	in, ok := input(w, r)
	if !ok {
		return
	}
	article, err := h.db.Update(r.Context(), id, authorID, in.Title, in.Content)
	if err != nil {
		failure(w, err)
		return
	}
	respond(w, http.StatusOK, article)
}

func (h handler) delete(w http.ResponseWriter, r *http.Request, authorID int64) {
	id, ok := positive(w, chi.URLParam(r, "id"))
	if !ok {
		return
	}
	if err := h.db.Delete(r.Context(), id, authorID); err != nil {
		failure(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
