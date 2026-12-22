package articleservice

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

var (
	ErrUnauthorized    = errors.New("unauthorized")
	ErrAuthUnavailable = errors.New("auth unavailable")
)

type AuthClient struct {
	endpoint string
	client   *http.Client
}

func NewAuthClient(baseURL string) *AuthClient {
	return &AuthClient{
		endpoint: baseURL + "/auth/verify",
		client: &http.Client{
			Timeout: 3 * time.Second,
			// Never forward the bearer token to a redirect target.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

func (a *AuthClient) Author(ctx context.Context, authorization string) (int64, error) {
	fields := strings.Fields(authorization)
	if len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
		return 0, ErrUnauthorized
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.endpoint, nil)
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrAuthUnavailable, err)
	}
	req.Header.Set("Authorization", authorization)
	res, err := a.client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrAuthUnavailable, err)
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusUnauthorized {
		return 0, ErrUnauthorized
	}
	if res.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("%w: status %d", ErrAuthUnavailable, res.StatusCode)
	}
	var identity struct {
		UserID int64 `json:"user_id"`
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 4097))
	if err != nil || len(data) > 4096 || json.Unmarshal(data, &identity) != nil || identity.UserID <= 0 {
		return 0, fmt.Errorf("%w: invalid verification response", ErrAuthUnavailable)
	}
	return identity.UserID, nil
}
