// Package client is the Goop API's Go client. It calls the routes apiv1 declares, building each
// request from the same struct tags the server reads, so it needs no generated code.
//
// schema.d.ts beside it is the TypeScript side: types for openapi-fetch, generated from
// ../openapi.yaml. After changing a route, run `go generate` here (it needs Node) and commit the result.
package client

//go:generate go -C .. run ./cmd/openapi openapi.yaml
// openapi-typescript supports only TypeScript 5, so it runs with its own copy instead of frontend/web's.
//go:generate npx --yes -p openapi-typescript@7.13.0 -p typescript@5.9.3 openapi-typescript ../openapi.yaml -o schema.d.ts

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"

	"github.com/qualanwoodard/goop/api-server/client/apiv1"
)

type Client struct {
	baseURL string
	http    *http.Client
}

// New returns a client for the API server at baseURL, such as http://localhost:8080.
func New(baseURL string, httpClient *http.Client) *Client {
	return &Client{baseURL: strings.TrimSuffix(baseURL, "/"), http: httpClient}
}

// Error is a response outside 2xx, with the problem details Huma sends.
type Error struct {
	Status int    `json:"status"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
}

func (e *Error) Error() string {
	return strings.TrimSuffix(fmt.Sprintf("%d %s: %s", e.Status, e.Title, e.Detail), ": ")
}

// Call sends in to op and returns its response. A response outside 2xx is an *Error.
func Call[I, O any](ctx context.Context, c *Client, op apiv1.Operation[I, O], in *I) (*O, error) {
	req, err := newRequest(ctx, c.baseURL, op, reflect.ValueOf(in).Elem())
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op.ID, err)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		e := &Error{Title: http.StatusText(resp.StatusCode)}
		json.NewDecoder(resp.Body).Decode(e) // best effort: a proxy's error page is not JSON
		e.Status = resp.StatusCode
		return nil, e
	}
	// shortcut: only the Body field is read; read header fields too once an output has one.
	out := new(O)
	if body := reflect.ValueOf(out).Elem().FieldByName("Body"); body.IsValid() && resp.StatusCode != http.StatusNoContent {
		if err := json.NewDecoder(resp.Body).Decode(body.Addr().Interface()); err != nil {
			return nil, fmt.Errorf("%s: decoding the response: %w", op.ID, err)
		}
	}
	return out, nil
}

// newRequest puts each field of in where its tag says: path, query, header, or the JSON Body.
func newRequest[I, O any](ctx context.Context, baseURL string, op apiv1.Operation[I, O], in reflect.Value) (*http.Request, error) {
	path, query, header := op.Path, url.Values{}, http.Header{}
	var body io.Reader
	for i := range in.NumField() {
		f, v := in.Type().Field(i), in.Field(i)
		if f.Name == "Body" {
			b, err := json.Marshal(v.Interface())
			if err != nil {
				return nil, err
			}
			body = bytes.NewReader(b)
			header.Set("Content-Type", "application/json")
			continue
		}
		for _, where := range []string{"path", "query", "header", "cookie"} {
			name, _, _ := strings.Cut(f.Tag.Get(where), ",")
			if name == "" {
				continue
			}
			if where == "cookie" {
				return nil, fmt.Errorf("field %s: cookie parameters are not supported", f.Name)
			}
			// shortcut: a zero query or header is left out, so the server's default applies; send it if a route ever needs an explicit zero.
			if where != "path" && v.IsZero() {
				continue
			}
			s, err := scalar(v)
			if err != nil {
				return nil, fmt.Errorf("field %s: %w", f.Name, err)
			}
			switch where {
			case "path":
				path = strings.Replace(path, "{"+name+"}", url.PathEscape(s), 1)
			case "query":
				query.Set(name, s)
			case "header":
				header.Set(name, s)
			}
		}
	}
	if strings.Contains(path, "{") {
		return nil, fmt.Errorf("path %s has a parameter no field fills", path)
	}
	u := baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, op.Method, u, body)
	if err != nil {
		return nil, err
	}
	req.Header = header
	return req, nil
}

// shortcut: scalars only; add slices (Huma joins them with commas) when a route takes one.
func scalar(v reflect.Value) (string, error) {
	switch v.Kind() {
	case reflect.String:
		return v.String(), nil
	case reflect.Bool:
		return strconv.FormatBool(v.Bool()), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(v.Uint(), 10), nil
	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(v.Float(), 'f', -1, 64), nil
	}
	return "", fmt.Errorf("unsupported type %s", v.Type())
}
