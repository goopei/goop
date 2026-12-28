// Package e2b is a small client for the E2B sandbox REST API.
package e2b

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client calls E2B's API, which creates and kills sandboxes. Sandbox gives a client for
// one sandbox, which runs commands in it.
type Client struct {
	apiURL        string
	sandboxDomain string
	apiKey        string
	http          *http.Client
}

// New makes a client for the API at apiURL, such as https://api.e2b.app, whose sandboxes
// are reached under sandboxDomain, such as e2b.app. A nil hc means http.DefaultClient;
// its Timeout also cuts off SandboxClient.Exec.
func New(apiURL, sandboxDomain, apiKey string, hc *http.Client) *Client {
	if hc == nil {
		hc = http.DefaultClient
	}
	return &Client{apiURL: strings.TrimSuffix(apiURL, "/"), sandboxDomain: sandboxDomain, apiKey: apiKey, http: hc}
}

type CreateSandboxInput struct {
	// Template is the template name or ID.
	Template TemplateID        `json:"templateID"`
	Timeout  int               `json:"timeout,omitempty"` // seconds
	EnvVars  map[string]string `json:"envVars,omitempty"`
	Metadata map[string]string `json:"metadata,omitempty"`
	Network  *Network          `json:"network,omitempty"`
	// AutoPause pauses the sandbox at its timeout, memory included, instead of killing it;
	// ConnectSandbox resumes it.
	AutoPause bool `json:"autoPause,omitempty"`
	// IdempotencyKey, if set, makes retries with the same key and input return the first
	// sandbox instead of creating another. 1-255 of a-z, 0-9 and -; scoped to the team.
	IdempotencyKey string `json:"-"`
}

// Network is a sandbox's network settings; nil leaves E2B's defaults.
type Network struct {
	// AllowPublicTraffic lets anyone reach the sandbox's ports at their public URLs. Without it,
	// requests need the sandbox's e2b-traffic-access-token header.
	AllowPublicTraffic bool `json:"allowPublicTraffic"`
}

type Sandbox struct {
	SandboxID  string     `json:"sandboxID"`
	TemplateID TemplateID `json:"templateID"`
	// EnvdAccessToken authenticates calls into the sandbox (see Client.Sandbox). E2B secures
	// every sandbox made by CreateSandbox, so they all have one.
	EnvdAccessToken string `json:"envdAccessToken"`
	// State is running or paused; GetSandbox sets it.
	State string `json:"state"`
}

// StatePaused is the State of a sandbox that timed out with AutoPause set.
const StatePaused = "paused"

// CreateSandbox starts a sandbox from a template.
func (c *Client) CreateSandbox(ctx context.Context, in CreateSandboxInput) (Sandbox, error) {
	var hdr http.Header
	if in.IdempotencyKey != "" {
		hdr = http.Header{"Idempotency-Key": {in.IdempotencyKey}}
	}
	var sb Sandbox
	return sb, c.do(ctx, http.MethodPost, "/v2/sandboxes", hdr, in, &sb)
}

// GetSandbox looks a running sandbox up, for its EnvdAccessToken when only its ID was kept.
func (c *Client) GetSandbox(ctx context.Context, sandboxID string) (Sandbox, error) {
	var sb Sandbox
	return sb, c.do(ctx, http.MethodGet, "/sandboxes/"+sandboxID, nil, nil, &sb)
}

// ConnectSandbox resumes the sandbox if it is paused, and makes it expire no sooner than d from
// now. A sandbox that no longer exists is a 404 Error.
func (c *Client) ConnectSandbox(ctx context.Context, sandboxID string, d time.Duration) error {
	return c.do(ctx, http.MethodPost, "/v2/sandboxes/"+sandboxID+"/connect", nil, map[string]int{"timeout": int(d.Seconds())}, nil)
}

// ListSandboxes returns the team's sandboxes whose metadata has every key and value in metadata.
// shortcut: reads only the first page (E2B's default page size), fine for the handful a metadata
// filter matches; follow X-Next-Token if a filter can match more.
func (c *Client) ListSandboxes(ctx context.Context, metadata map[string]string) ([]Sandbox, error) {
	filter := url.Values{}
	for k, v := range metadata {
		filter.Set(k, v)
	}
	// The API wants the metadata query URL-encoded inside the metadata parameter.
	path := "/v2/sandboxes?" + url.Values{"metadata": {filter.Encode()}}.Encode()
	var sbs []Sandbox
	return sbs, c.do(ctx, http.MethodGet, path, nil, nil, &sbs)
}

// SetSandboxTimeout makes the sandbox expire d from now, replacing its current deadline, earlier
// or later.
func (c *Client) SetSandboxTimeout(ctx context.Context, sandboxID string, d time.Duration) error {
	return c.do(ctx, http.MethodPost, "/sandboxes/"+sandboxID+"/timeout", nil, map[string]int{"timeout": int(d.Seconds())}, nil)
}

// KillSandbox stops a sandbox. A sandbox that is already gone is not an error.
func (c *Client) KillSandbox(ctx context.Context, sandboxID string) error {
	err := c.do(ctx, http.MethodDelete, "/sandboxes/"+sandboxID, nil, nil, nil)
	if e, ok := err.(*Error); ok && e.StatusCode == http.StatusNotFound {
		return nil
	}
	return err
}

// Error is a non-2xx response from the API.
type Error struct {
	StatusCode int
	// Code is the API's error_code, such as idempotency_request_mismatch; empty if none.
	Code string
	// NoRetry is set when the API answered Should-Retry: false.
	NoRetry bool
	Body    string
}

func (e *Error) Error() string { return fmt.Sprintf("e2b: %d: %s", e.StatusCode, e.Body) }

func (c *Client) do(ctx context.Context, method, path string, hdr http.Header, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.apiURL+path, body)
	if err != nil {
		return err
	}
	for k, v := range hdr {
		req.Header[k] = v
	}
	req.Header.Set("X-API-Key", c.apiKey)
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return responseError(resp)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// responseError reads a non-2xx response. The API names its code error_code and envd names it code.
func responseError(resp *http.Response) *Error {
	msg, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	var body struct {
		APICode  string `json:"error_code"`
		EnvdCode string `json:"code"`
	}
	json.Unmarshal(msg, &body) // best effort: the raw body is kept either way
	code := body.APICode
	if code == "" {
		code = body.EnvdCode
	}
	return &Error{
		StatusCode: resp.StatusCode,
		Code:       code,
		NoRetry:    resp.Header.Get("Should-Retry") == "false",
		Body:       strings.TrimSpace(string(msg)),
	}
}
