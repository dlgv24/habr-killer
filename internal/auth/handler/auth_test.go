package authhandler

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	authmodel "github.com/dlgv24/habr-killer/internal/auth/model"
	authservice "github.com/dlgv24/habr-killer/internal/auth/service"
)

func post(api http.Handler, path, body, access string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, "/auth/"+path, strings.NewReader(body))
	if access != "" {
		r.Header.Set("Authorization", "Bearer "+access)
	}
	w := httptest.NewRecorder()
	api.ServeHTTP(w, r)
	return w
}

func apiFor(db authservice.Store) http.Handler {
	return http.StripPrefix("/auth", Routes(authservice.New(db, []byte(rand.Text()+rand.Text()))))
}

func TestInvalidRequests(t *testing.T) {
	api := apiFor(nil)
	for _, tc := range []struct {
		path, body string
		status     int
	}{
		{"register", `{"email":"invalid","password":"123456789"}`, 400},
		{"register", `{"email":"a@example.org","password":"short"}`, 400},
		{"refresh", `{"refresh_token":"x"} {}`, 400},
		{"logout", `{}`, 400},
		{"login", `{"other":true}`, 400},
		{"verify", "", 401},
	} {
		if w := post(api, tc.path, tc.body, ""); w.Code != tc.status {
			t.Errorf("%s: got %d", tc.path, w.Code)
		}
	}
}

func TestAuthPostgres(t *testing.T) {
	url := os.Getenv("AUTH_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requires a migrated test database")
	}
	// Match cmd/auth: requests must work after the startup context is canceled.
	startupCtx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	db, err := authmodel.NewUserDB(startupCtx, url)
	cancel()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	api := apiFor(db)
	check := func(w *httptest.ResponseRecorder, status int, dst any) {
		t.Helper()
		if w.Code != status {
			t.Fatalf("expected %d, got %d", status, w.Code)
		}
		if dst != nil {
			if err := json.Unmarshal(w.Body.Bytes(), dst); err != nil {
				t.Fatal(err)
			}
		}
	}
	creds := fmt.Sprintf(`{"email":"%s@EXAMPLE.org","password":"test-password"}`, rand.Text())
	var user, verified struct {
		ID int64 `json:"user_id"`
	}
	check(post(api, "register", creds, ""), 201, &user)
	creds = strings.ToLower(creds)
	check(post(api, "register", creds, ""), 409, nil)
	check(post(api, "login", strings.Replace(creds, "test-password", "bad-password", 1), ""), 401, nil)
	var first, next authservice.Tokens
	check(post(api, "login", creds, ""), 200, &first)
	check(post(api, "verify", "", first.Access), 200, &verified)
	if user.ID == 0 || user.ID != verified.ID || first.Refresh == "" {
		t.Fatal("unexpected session")
	}
	check(post(api, "verify", "", first.Refresh), 401, nil)
	body := fmt.Sprintf(`{"refresh_token":%q}`, first.Refresh)
	results := make(chan *httptest.ResponseRecorder, 2)
	for range 2 {
		go func() { results <- post(api, "refresh", body, "") }()
	}
	a, b := <-results, <-results
	if a.Code == 401 {
		a, b = b, a
	}
	check(a, 200, &next)
	check(b, 401, nil)
	if first.Access == next.Access || first.Refresh == next.Refresh {
		t.Fatal("tokens not rotated")
	}
	check(post(api, "verify", "", next.Access), 200, nil)
	body = fmt.Sprintf(`{"refresh_token":%q}`, next.Refresh)
	check(post(api, "logout", body, ""), 204, nil)
	check(post(api, "verify", "", next.Access), 401, nil)
	check(post(api, "verify", "", first.Access), 401, nil)
	check(post(api, "refresh", body, ""), 401, nil)
}
