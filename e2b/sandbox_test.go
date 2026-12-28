package e2b

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func frame(flags byte, s string) []byte {
	return append(binary.BigEndian.AppendUint32([]byte{flags}, uint32(len(s))), s...)
}

func b64(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

func TestExec(t *testing.T) {
	var frames [][]byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/process.Process/Start" || r.Header.Get("X-Access-Token") != "tok" ||
			r.Header.Get("Content-Type") != "application/connect+json" {
			t.Errorf("bad request: %s %v", r.URL.Path, r.Header)
		}
		raw, _ := io.ReadAll(r.Body)
		var req struct {
			Process struct {
				Cmd  string
				Args []string
				Cwd  string
			}
		}
		if raw[0] != 0 || int(binary.BigEndian.Uint32(raw[1:5])) != len(raw)-5 || json.Unmarshal(raw[5:], &req) != nil {
			t.Fatalf("bad frame %q", raw)
		}
		if req.Process.Cmd != "/bin/bash" || len(req.Process.Args) != 3 || req.Process.Args[2] != "echo hi" || req.Process.Cwd != "/w" {
			t.Errorf("bad process %+v", req.Process)
		}
		for _, f := range frames {
			w.Write(f)
		}
	}))
	defer srv.Close()
	sb, err := New("", "", "", nil).Sandbox("sb1", "tok")
	if err != nil {
		t.Fatal(err)
	}
	sb.base = srv.URL
	in := ExecInput{Cmd: "echo hi", Cwd: "/w"}

	frames = [][]byte{
		frame(0, `{"event":{"start":{"pid":7}}}`),
		frame(0, `{"event":{"keepalive":{}}}`),
		frame(0, `{"event":{"data":{"stdout":"`+b64("hi\n")+`"}}}`),
		frame(0, `{"event":{"data":{"stderr":"`+b64("oops")+`"}}}`),
		frame(0, `{"event":{"end":{"exitCode":3,"exited":true,"status":"exit status 3"}}}`),
		frame(2, `{}`),
	}
	var stdout, stderr strings.Builder
	captured := in
	captured.Stdout, captured.Stderr = &stdout, &stderr
	res, err := sb.Exec(context.Background(), captured)
	var exit *ExitError
	if !errors.As(err, &exit) || exit.ExitCode != 3 || err.Error() != "e2b exec: echo exited 3\noops" || exit.Stderr != "oops" ||
		res != (ExecResult{ExitCode: 3}) || stdout.String() != "hi\n" || stderr.String() != "oops" {
		t.Fatalf("got %+v, %v, stdout %q, stderr %q", res, err, stdout.String(), stderr.String())
	}
	// Without writers the output is dropped, not an error of its own.
	if res, err := sb.Exec(context.Background(), in); !errors.As(err, &exit) || res.ExitCode != 3 {
		t.Fatalf("without writers: got %+v, %v", res, err)
	}

	frames = [][]byte{frame(0, `{"event":{"end":{"exitCode":0,"exited":true}}}`), frame(2, `{}`)}
	if res, err := sb.Exec(context.Background(), in); err != nil || res.ExitCode != 0 {
		t.Fatalf("exit 0: got %+v, %v", res, err)
	}

	frames = [][]byte{frame(2, `{"error":{"code":"not_found","message":"no such dir"}}`)}
	if _, err := sb.Exec(context.Background(), in); err == nil || err.(*Error).Code != "not_found" {
		t.Fatalf("want stream error, got %v", err)
	}

	frames = [][]byte{frame(0, `{"event":{"start":{"pid":7}}}`)}
	if _, err := sb.Exec(context.Background(), in); err == nil {
		t.Fatal("want error when the stream is cut off")
	}
}

func TestSandbox(t *testing.T) {
	c := New("https://api.e2b.app", "e2b.app", "", nil)
	if sb, err := c.Sandbox("sb1", "tok"); err != nil || sb.base != "https://49983-sb1.e2b.app" {
		t.Fatal(sb, err)
	}
	if _, err := c.Sandbox("sb1", ""); err == nil {
		t.Fatal("want error without an access token")
	}
}

func TestTail(t *testing.T) {
	tl := &tail{max: 4}
	tl.Write([]byte("abc"))
	tl.Write([]byte("def"))
	if string(tl.b) != "cdef" {
		t.Fatalf("got %q, want the last 4 bytes", tl.b)
	}
}

func TestExecWithArgs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var req struct {
			Process struct {
				Cmd  string
				Args []string
			}
		}
		json.Unmarshal(raw[5:], &req)
		if req.Process.Cmd != "chmod" || strings.Join(req.Process.Args, " ") != "755 /a b" {
			t.Errorf("ran %+v, want chmod with its args and no shell", req.Process)
		}
		w.Write(frame(0, `{"event":{"end":{"exitCode":0,"exited":true}}}`))
		w.Write(frame(2, `{}`))
	}))
	defer srv.Close()
	sb, _ := New("", "", "", nil).Sandbox("sb1", "tok")
	sb.base = srv.URL
	if _, err := sb.Exec(context.Background(), ExecInput{Cmd: "chmod", Args: []string{"755", "/a b"}}); err != nil {
		t.Fatal(err)
	}
}

func TestWriteFile(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("path") == "full" {
			http.Error(w, `{"message":"no space"}`, http.StatusInsufficientStorage)
			return
		}
		body, _ := io.ReadAll(r.Body)
		if r.Method != http.MethodPost || r.URL.Path != "/files" || r.URL.Query().Get("path") != ".goop/bin/x" ||
			r.URL.Query().Get("username") != "user" || r.Header.Get("X-Access-Token") != "tok" || string(body) != "data" {
			t.Errorf("bad request: %s %s %v %q", r.Method, r.URL, r.Header, body)
		}
		w.Write([]byte(`[{"path":"/home/user/.goop/bin/x","name":"x","type":"file"}]`))
	}))
	defer srv.Close()
	sb, _ := New("", "", "", nil).Sandbox("sb1", "tok")
	sb.base = srv.URL

	got, err := sb.WriteFile(context.Background(), ".goop/bin/x", strings.NewReader("data"), "user")
	if err != nil || got != "/home/user/.goop/bin/x" {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := sb.WriteFile(context.Background(), "full", strings.NewReader("data"), "user"); err == nil {
		t.Fatal("want an error for a 507")
	}
}
