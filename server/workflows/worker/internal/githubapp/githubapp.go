// Package githubapp gives activities GitHub clients that act as the Goop GitHub App, each limited
// to one repository and expiring within the hour, so no user's credentials reach the worker.
package githubapp

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/go-github/v93/github"
	"go.temporal.io/sdk/temporal"
)

// App is the Goop GitHub App, holding its private key. It is safe for concurrent use.
type App struct {
	clientID string
	key      *rsa.PrivateKey
	apiURL   string
}

// New makes the App with clientID and its PEM private key, calling the API at apiURL
// (https://api.github.com/ for github.com).
func New(clientID string, privateKey []byte, apiURL string) (*App, error) {
	block, _ := pem.Decode(privateKey)
	if block == nil {
		return nil, errors.New("githubapp: private key is not PEM")
	}
	// GitHub hands out PKCS#1 keys ("BEGIN RSA PRIVATE KEY").
	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("githubapp: private key: %w", err)
	}
	return &App{clientID: clientID, key: key, apiURL: apiURL}, nil
}

// Client returns a client for repo ("owner/name") that can read its contents. Call it at the start
// of each activity and drop the client after: its token lasts an hour, and a retry gets a fresh one.
func (a *App) Client(ctx context.Context, repo string) (*github.Client, error) {
	tok, err := a.Token(ctx, repo)
	if err != nil {
		return nil, err
	}
	return github.NewClient(github.WithAuthToken(tok), github.WithURLs(&a.apiURL, nil))
}

// Token returns an installation token for repo ("owner/name") limited to that one repository and to
// contents:read, which is all `git clone` over HTTPS needs. It expires within the hour.
func (a *App) Token(ctx context.Context, repo string) (string, error) {
	owner, name, ok := strings.Cut(repo, "/")
	if !ok {
		return "", temporal.NewNonRetryableApplicationError(fmt.Sprintf("githubapp: %q is not owner/name", repo), "BadRepo", nil)
	}
	jwt, err := signJWT(a.key, a.clientID, time.Now())
	if err != nil {
		return "", err
	}
	app, err := github.NewClient(github.WithAuthToken(jwt), github.WithURLs(&a.apiURL, nil))
	if err != nil {
		return "", err
	}
	inst, _, err := app.Apps.GetRepositoryInstallation(ctx, owner, name)
	if IsNotFound(err) {
		return "", temporal.NewNonRetryableApplicationError(fmt.Sprintf("githubapp: the App is not installed on %s", repo), "NotInstalled", err)
	}
	if err != nil {
		return "", Classify(err)
	}
	tok, _, err := app.Apps.CreateInstallationToken(ctx, inst.GetID(), &github.InstallationTokenOptions{
		Repositories: []string{name},
		Permissions:  &github.InstallationPermissions{Contents: github.Ptr("read")},
	})
	if statusCode(err) == http.StatusUnprocessableEntity {
		return "", temporal.NewNonRetryableApplicationError(
			fmt.Sprintf("githubapp: the App's installation on %s is not granted contents:read; "+
				"add it to the App's permissions and accept them on the installation", repo),
			"PermissionsNotGranted", err)
	}
	if err != nil {
		return "", Classify(err)
	}
	return tok.GetToken(), nil
}

// IsNotFound reports whether err is GitHub answering 404, which it also does for a private
// repository the token cannot see.
func IsNotFound(err error) bool {
	return statusCode(err) == http.StatusNotFound
}

// Classify makes a GitHub error that retrying cannot fix non-retryable for Temporal: a 4xx means
// the request itself was refused. Rate limits (429, and GitHub's rate-limit 403s) and timeouts
// (408) pass through unchanged, as do 5xx and network errors, so Temporal retries them.
func Classify(err error) error {
	var rate *github.RateLimitError
	var abuse *github.AbuseRateLimitError
	if errors.As(err, &rate) || errors.As(err, &abuse) {
		return err
	}
	code := statusCode(err)
	if code < 400 || code >= 500 || code == http.StatusRequestTimeout || code == http.StatusTooManyRequests {
		return err
	}
	return temporal.NewNonRetryableApplicationError(err.Error(), fmt.Sprintf("GitHub%d", code), err)
}

// statusCode is the HTTP status of a GitHub error response, or 0 if err is not one.
func statusCode(err error) int {
	var e *github.ErrorResponse
	if errors.As(err, &e) && e.Response != nil {
		return e.Response.StatusCode
	}
	return 0
}

// signJWT makes the App's proof of identity: claims naming it, signed RS256 with its private key.
func signJWT(key *rsa.PrivateKey, issuer string, now time.Time) (string, error) {
	enc := base64.RawURLEncoding
	// Backdated a minute for clock skew; GitHub refuses an expiry more than 10 minutes out.
	claims, err := json.Marshal(map[string]any{"iss": issuer, "iat": now.Add(-time.Minute).Unix(), "exp": now.Add(9 * time.Minute).Unix()})
	if err != nil {
		return "", err
	}
	unsigned := enc.EncodeToString([]byte(`{"alg":"RS256","typ":"JWT"}`)) + "." + enc.EncodeToString(claims)
	sum := sha256.Sum256([]byte(unsigned))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}
	return unsigned + "." + enc.EncodeToString(sig), nil
}
