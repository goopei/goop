// Package github signs users in to GitHub through a GitHub App's OAuth flow.
package github

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/qualanwoodard/goop/api-server/internal/connect"
)

type Config struct {
	// URL is the GitHub website and APIURL its API, without trailing slashes.
	URL    string
	APIURL string
	// ClientID and ClientSecret belong to the GitHub App.
	ClientID     string
	ClientSecret string
	// CallbackURL is our callback route as the browser reaches it; the App must list it.
	CallbackURL string
}

type Service struct {
	httpClient *http.Client
	cfg        Config
}

func New(httpClient *http.Client, cfg Config) *Service {
	return &Service{httpClient: httpClient, cfg: cfg}
}

func (s *Service) AuthURL(state string) string {
	q := url.Values{"client_id": {s.cfg.ClientID}, "redirect_uri": {s.cfg.CallbackURL}, "state": {state}}
	return s.cfg.URL + "/login/oauth/authorize?" + q.Encode()
}

func (s *Service) Exchange(ctx context.Context, code string) (connect.Connection, error) {
	c, err := s.token(ctx, url.Values{"code": {code}, "redirect_uri": {s.cfg.CallbackURL}})
	if err != nil {
		return connect.Connection{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.cfg.APIURL+"/user", nil)
	if err != nil {
		return connect.Connection{}, err
	}
	req.Header.Set("Authorization", "Bearer "+c.AccessToken)
	var user struct {
		Login string `json:"login"`
	}
	if err := s.do(req, &user); err != nil {
		return connect.Connection{}, err
	}
	c.Account = user.Login
	return c, nil
}

func (s *Service) Refresh(ctx context.Context, refreshToken string) (connect.Connection, error) {
	return s.token(ctx, url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refreshToken}})
}

// token asks GitHub's token endpoint for tokens; grant holds what differs between a first sign-in and a refresh.
func (s *Service) token(ctx context.Context, grant url.Values) (connect.Connection, error) {
	grant.Set("client_id", s.cfg.ClientID)
	grant.Set("client_secret", s.cfg.ClientSecret)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.URL+"/login/oauth/access_token", strings.NewReader(grant.Encode()))
	if err != nil {
		return connect.Connection{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	var tok struct {
		AccessToken           string `json:"access_token"`
		ExpiresIn             int    `json:"expires_in"`
		RefreshToken          string `json:"refresh_token"`
		RefreshTokenExpiresIn int    `json:"refresh_token_expires_in"`
		// GitHub reports a refused grant with status 200 and these fields.
		Error            string `json:"error"`
		ErrorDescription string `json:"error_description"`
	}
	if err := s.do(req, &tok); err != nil {
		return connect.Connection{}, err
	}
	if tok.AccessToken == "" {
		return connect.Connection{}, fmt.Errorf("github: no token: %s: %s", tok.Error, tok.ErrorDescription)
	}
	now := time.Now()
	expiry := func(seconds int) time.Time {
		if seconds == 0 {
			return time.Time{}
		}
		return now.Add(time.Duration(seconds) * time.Second)
	}
	return connect.Connection{
		AccessToken:      tok.AccessToken,
		RefreshToken:     tok.RefreshToken,
		AccessExpiresAt:  expiry(tok.ExpiresIn),
		RefreshExpiresAt: expiry(tok.RefreshTokenExpiresIn),
	}, nil
}

func (s *Service) do(req *http.Request, out any) error {
	req.Header.Set("Accept", "application/json")
	res, err := s.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(res.Body, 512))
		return fmt.Errorf("github %s %s: %s: %s", req.Method, req.URL.Path, res.Status, body)
	}
	return json.NewDecoder(res.Body).Decode(out)
}

// ListRepos returns, as owner/name, the repositories the user behind token can reach through the
// GitHub App: those of every account the app is installed on that the user has access to.
func (s *Service) ListRepos(ctx context.Context, token string) ([]string, error) {
	get := func(path string, out any) error {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.cfg.APIURL+path, nil)
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+token)
		return s.do(req, out)
	}
	// shortcut: the first 100 installations and the first 100 repositories of each; follow the
	// Link header when someone has more.
	var installations struct {
		Installations []struct {
			ID int64 `json:"id"`
		} `json:"installations"`
	}
	if err := get("/user/installations?per_page=100", &installations); err != nil {
		return nil, err
	}
	found := []string{}
	for _, in := range installations.Installations {
		var repos struct {
			Repositories []struct {
				FullName string `json:"full_name"`
			} `json:"repositories"`
		}
		if err := get(fmt.Sprintf("/user/installations/%d/repositories?per_page=100", in.ID), &repos); err != nil {
			return nil, err
		}
		for _, r := range repos.Repositories {
			found = append(found, r.FullName)
		}
	}
	return found, nil
}
