package github

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestExchange(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/login/oauth/access_token":
			r.ParseForm()
			if r.Form.Get("client_secret") != "secret" {
				t.Errorf("token form = %v", r.Form)
			}
			if r.Form.Get("grant_type") == "refresh_token" && r.Form.Get("refresh_token") == "rt" {
				w.Write([]byte(`{"access_token":"at2","expires_in":28800,"refresh_token":"rt2"}`))
				return
			}
			if r.Form.Get("code") != "good" {
				w.Write([]byte(`{"error":"bad_verification_code"}`)) // GitHub answers 200 here
				return
			}
			w.Write([]byte(`{"access_token":"at","expires_in":28800,"refresh_token":"rt","refresh_token_expires_in":15897600}`))
		case "/user":
			if r.Header.Get("Authorization") != "Bearer at" {
				t.Errorf("Authorization = %q", r.Header.Get("Authorization"))
			}
			w.Write([]byte(`{"login":"octocat"}`))
		}
	}))
	defer srv.Close()
	s := New(srv.Client(), Config{URL: srv.URL, APIURL: srv.URL, ClientID: "id", ClientSecret: "secret", CallbackURL: "http://cb"})

	if u := s.AuthURL("st"); !strings.Contains(u, "client_id=id") || !strings.Contains(u, "state=st") || !strings.Contains(u, "redirect_uri=http%3A%2F%2Fcb") {
		t.Errorf("AuthURL = %s", u)
	}
	c, err := s.Exchange(context.Background(), "good")
	if err != nil || c.Account != "octocat" || c.AccessToken != "at" || c.RefreshToken != "rt" || c.AccessExpiresAt.IsZero() {
		t.Errorf("Exchange = %+v, %v", c, err)
	}
	if c, err := s.Refresh(context.Background(), "rt"); err != nil || c.AccessToken != "at2" || c.RefreshToken != "rt2" {
		t.Errorf("Refresh = %+v, %v", c, err)
	}
	if _, err := s.Exchange(context.Background(), "bad"); err == nil {
		t.Error("Exchange of a refused code = nil error, want an error")
	}
}

func TestListRepos(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer ut" {
			t.Errorf("Authorization = %q", r.Header.Get("Authorization"))
		}
		switch r.URL.Path {
		case "/user/installations":
			w.Write([]byte(`{"total_count":2,"installations":[{"id":11,"account":{"login":"goop-labs"}},{"id":22}]}`))
		case "/user/installations/11/repositories":
			w.Write([]byte(`{"total_count":2,"repositories":[{"id":1,"full_name":"goop-labs/Goop","private":true},{"full_name":"goop-labs/goop-templates"}]}`))
		case "/user/installations/22/repositories":
			w.Write([]byte(`{"repositories":[{"full_name":"octocat/hello"}]}`))
		case "/user/installations/33/repositories":
			w.WriteHeader(http.StatusForbidden)
		default:
			t.Errorf("unexpected request %s", r.URL)
		}
	}))
	defer srv.Close()
	s := New(srv.Client(), Config{APIURL: srv.URL})

	got, err := s.ListRepos(context.Background(), "ut")
	if want := "goop-labs/Goop goop-labs/goop-templates octocat/hello"; err != nil || strings.Join(got, " ") != want {
		t.Errorf("ListRepos = %v, %v; want %q", got, err, want)
	}
}

func TestListReposFails(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"message":"Bad credentials"}`))
	}))
	defer srv.Close()
	s := New(srv.Client(), Config{APIURL: srv.URL})
	if got, err := s.ListRepos(context.Background(), "expired"); err == nil {
		t.Errorf("ListRepos with a refused token = %v, nil; want an error", got)
	}
}
