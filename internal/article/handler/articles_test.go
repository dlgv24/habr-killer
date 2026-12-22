package articlehandler

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	articlemodel "github.com/dlgv24/habr-killer/internal/article/model"
	articleservice "github.com/dlgv24/habr-killer/internal/article/service"
	authhandler "github.com/dlgv24/habr-killer/internal/auth/handler"
	authmodel "github.com/dlgv24/habr-killer/internal/auth/model"
	authservice "github.com/dlgv24/habr-killer/internal/auth/service"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestArticleInput(t *testing.T) {
	for _, test := range []struct {
		body   string
		status int
	}{
		{`{"title":"  Go  ","content":"Пример"}`, 200},
		{`{"title":"Go","content":" "}`, 400},
		{`{"title":"Go","content":"text","author_id":1}`, 400},
		{`{"title":"Go","content":"text"} {}`, 400},
		{`{"title":"` + strings.Repeat("я", 256) + `","content":"text"}`, 400},
		{`{"title":"Go","content":"` + strings.Repeat("a", 1<<20) + `"}`, 413},
	} {
		w := httptest.NewRecorder()
		in, ok := input(w, httptest.NewRequest("POST", "/articles", strings.NewReader(test.body)))
		if w.Code != test.status || ok != (test.status == 200) || (ok && in.Title != "Go") {
			t.Errorf("status %d, want %d", w.Code, test.status)
		}
	}
}

func TestArticlesWithAuth(t *testing.T) {
	authURL, articleURL := os.Getenv("AUTH_TEST_DATABASE_URL"), os.Getenv("ARTICLE_TEST_DATABASE_URL")
	if authURL == "" || articleURL == "" {
		t.Skip("requires migrated auth and article test databases")
	}
	db, err := authmodel.NewUserDB(t.Context(), authURL)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	pool, err := pgxpool.New(t.Context(), articleURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	auth := authservice.New(db, []byte(rand.Text()+rand.Text()))
	router := chi.NewRouter()
	router.Mount("/auth", authhandler.Routes(auth))
	server := httptest.NewServer(router)
	defer server.Close()
	api := chi.NewRouter()
	api.Mount("/", Routes(articlemodel.New(pool), articleservice.NewAuthClient(server.URL)))

	login := func() (int64, authservice.Tokens) {
		t.Helper()
		email := rand.Text() + "@example.org"
		password := rand.Text()
		id, err := auth.Register(t.Context(), email, password)
		if err != nil {
			t.Fatal(err)
		}
		pair, err := auth.Login(t.Context(), email, password)
		if err != nil {
			t.Fatal(err)
		}
		return id, pair
	}
	request := func(method, path, token, body string, status int, result any) {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		api.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s %s: got %d, want %d", method, path, w.Code, status)
		}
		if result != nil {
			if err := json.Unmarshal(w.Body.Bytes(), result); err != nil {
				t.Fatal(err)
			}
		}
	}

	author, first := login()
	_, other := login()
	const body = `{"title":"Go","content":"Первая публикация"}`
	var article articlemodel.Article
	request("POST", "/articles", "", body, 401, nil)
	request("POST", "/articles", first.Refresh, body, 401, nil)
	request("POST", "/articles", first.Access, body, 201, &article)
	if article.ID <= 0 || article.AuthorID != author || article.Content != "Первая публикация" {
		t.Fatal("incorrect article or author")
	}
	path := fmt.Sprintf("/articles/%d", article.ID)
	const update = `{"title":"New","content":"Обновление"}`
	request("PUT", path, other.Access, update, 404, nil)
	request("DELETE", path, other.Access, "", 404, nil)
	var read articlemodel.Article
	request("GET", path, "", "", 200, &read)
	if read.Title != "Go" || read.AuthorID != author {
		t.Fatal("article changed by another user")
	}
	request("PUT", path, first.Access, update, 200, &read)
	if read.Title != "New" || read.AuthorID != author {
		t.Fatal("update failed")
	}
	var page []articlemodel.Summary
	request("GET", fmt.Sprintf("/articles?limit=1&before=%d", article.ID+1), "", "", 200, &page)
	if len(page) != 1 || page[0].ID != article.ID {
		t.Fatal("unexpected page")
	}
	request("DELETE", path, first.Access, "", 204, nil)
	request("GET", path, "", "", 404, nil)
	if err := auth.Logout(t.Context(), first.Refresh); err != nil {
		t.Fatal(err)
	}
	request("POST", "/articles", first.Access, body, 401, nil)
	server.Close()
	request("POST", "/articles", other.Access, body, 503, nil)
	request("GET", "/articles", "", "", 200, nil)
}
