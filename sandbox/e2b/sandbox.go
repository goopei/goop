package e2b

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// envd is the agent inside every sandbox; it serves Connect RPC on this port.
const envdPort = 49983

// maxFrame bounds one streamed message from the sandbox, so a bad stream cannot exhaust memory.
const maxFrame = 16 << 20

// SandboxClient calls envd, the agent inside one sandbox.
type SandboxClient struct {
	id    string
	token string
	base  string // https://49983-<id>.<domain>
	http  *http.Client
}

// Sandbox gives a client for the sandbox with this ID. accessToken is the sandbox's
// EnvdAccessToken, from CreateSandbox or GetSandbox.
func (c *Client) Sandbox(id, accessToken string) (*SandboxClient, error) {
	if id == "" || accessToken == "" {
		return nil, errors.New("e2b: a sandbox client needs the sandbox's ID and access token")
	}
	return &SandboxClient{
		id:    id,
		token: accessToken,
		base:  fmt.Sprintf("https://%d-%s.%s", envdPort, id, c.sandboxDomain),
		http:  c.http,
	}, nil
}

// SandboxURL is where the public internet reaches port in sandbox id.
func (c *Client) SandboxURL(id string, port int) string {
	return fmt.Sprintf("https://%d-%s.%s", port, id, c.sandboxDomain)
}

type ExecInput struct {
	// Cmd runs as /bin/bash -l -c Cmd, as E2B's SDKs run commands; or, when Args is not nil, as a
	// program run with Args and no shell, for images that may have no bash. A program without a
	// slash is looked up in PATH.
	Cmd  string
	Args []string
	Cwd  string            // empty means the user's home directory
	Envs map[string]string // added to the sandbox's environment
	User string            // empty means envd's default user
	// Stdout and Stderr receive the command's output as it streams in; nil discards it, so output
	// is only held in memory when the caller asks for it (e.g. with a strings.Builder).
	Stdout io.Writer
	Stderr io.Writer
}

type ExecResult struct {
	ExitCode int
	// Error is envd's description of why the command did not exit normally, such as a signal.
	Error string
}

// ExitError is Exec's error when the command ran but exited non-zero or did not exit normally.
// Use errors.As to tell it apart from a failure to run the command at all.
type ExitError struct {
	ExecResult
	Cmd string // the command's first word, so the message names it without its arguments
	// Stderr is the end of what the command wrote to stderr, which usually says why it failed.
	Stderr string
}

func (e *ExitError) Error() string {
	msg := fmt.Sprintf("e2b exec: %s exited %d", e.Cmd, e.ExitCode)
	if e.ExecResult.Error != "" {
		msg += ": " + e.ExecResult.Error
	}
	if e.Stderr != "" {
		msg += "\n" + e.Stderr
	}
	return msg
}

// stderrTail is how much of a command's stderr an ExitError keeps.
const stderrTail = 2048

// tail keeps the last max bytes written to it.
type tail struct {
	b   []byte
	max int
}

func (t *tail) Write(p []byte) (int, error) {
	t.b = append(t.b, p...)
	if len(t.b) > t.max {
		t.b = t.b[len(t.b)-t.max:]
	}
	return len(p), nil
}

// Exec runs a command in the sandbox and waits for it to finish. A command that exits non-zero
// or does not exit normally returns its result with an *ExitError. Cancelling ctx stops waiting
// but not the command.
func (s *SandboxClient) Exec(ctx context.Context, in ExecInput) (ExecResult, error) {
	process := map[string]any{"cmd": "/bin/bash", "args": []string{"-l", "-c", in.Cmd}}
	if in.Args != nil {
		process = map[string]any{"cmd": in.Cmd, "args": in.Args}
	}
	if in.Cwd != "" {
		process["cwd"] = in.Cwd
	}
	if len(in.Envs) > 0 {
		process["envs"] = in.Envs
	}
	msg, err := json.Marshal(map[string]any{"process": process, "stdin": false})
	if err != nil {
		return ExecResult{}, err
	}
	// Connect streaming: each message is a flags byte, a big-endian length, then the JSON.
	frame := append(binary.BigEndian.AppendUint32([]byte{0}, uint32(len(msg))), msg...)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.base+"/process.Process/Start", bytes.NewReader(frame))
	if err != nil {
		return ExecResult{}, err
	}
	req.Header.Set("Content-Type", "application/connect+json")
	req.Header.Set("Connect-Protocol-Version", "1")
	req.Header.Set("Keepalive-Ping-Interval", "50") // envd pings, so idle proxies keep long commands open
	req.Header.Set("X-Access-Token", s.token)
	if in.User != "" {
		req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(in.User+":")))
	}
	resp, err := s.http.Do(req)
	if err != nil {
		return ExecResult{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ExecResult{}, responseError(resp)
	}

	var res *ExecResult
	stderr := &tail{max: stderrTail} // kept for the ExitError, whether or not the caller reads stderr
	for {
		var head [5]byte
		if _, err := io.ReadFull(resp.Body, head[:]); err != nil {
			return ExecResult{}, fmt.Errorf("e2b exec: stream ended early: %w", err)
		}
		n := binary.BigEndian.Uint32(head[1:])
		if n > maxFrame {
			return ExecResult{}, fmt.Errorf("e2b exec: %d-byte message exceeds %d", n, maxFrame)
		}
		body := make([]byte, n)
		if _, err := io.ReadFull(resp.Body, body); err != nil {
			return ExecResult{}, fmt.Errorf("e2b exec: stream ended early: %w", err)
		}

		if head[0]&0x02 != 0 { // end of stream, carrying an error if the call failed
			var end struct {
				Error *struct{ Code, Message string } `json:"error"`
			}
			if err := json.Unmarshal(body, &end); err != nil {
				return ExecResult{}, fmt.Errorf("e2b exec: bad end of stream: %w", err)
			}
			if end.Error != nil {
				return ExecResult{}, &Error{StatusCode: resp.StatusCode, Code: end.Error.Code, Body: end.Error.Message}
			}
			if res == nil {
				return ExecResult{}, errors.New("e2b exec: stream ended before the command did")
			}
			if res.ExitCode != 0 || res.Error != "" {
				cmd, _, _ := strings.Cut(strings.TrimSpace(in.Cmd), " ")
				return *res, &ExitError{ExecResult: *res, Cmd: cmd, Stderr: strings.TrimSpace(string(stderr.b))}
			}
			return *res, nil
		}

		var m struct {
			Event struct {
				Data *struct{ Stdout, Stderr []byte } `json:"data"` // base64 in JSON
				End  *struct {
					ExitCode int    `json:"exitCode"`
					Error    string `json:"error"`
				} `json:"end"`
			} `json:"event"`
		}
		if err := json.Unmarshal(body, &m); err != nil {
			return ExecResult{}, fmt.Errorf("e2b exec: bad message: %w", err)
		}
		if d := m.Event.Data; d != nil {
			if err := write(in.Stdout, d.Stdout); err != nil {
				return ExecResult{}, err
			}
			stderr.Write(d.Stderr)
			if err := write(in.Stderr, d.Stderr); err != nil {
				return ExecResult{}, err
			}
		}
		if e := m.Event.End; e != nil {
			res = &ExecResult{ExitCode: e.ExitCode, Error: e.Error}
		}
	}
}

// WriteFile writes r to path in the sandbox, as user (empty means envd's default user), creating
// its parent directories and replacing any file there. A relative path is under the user's home.
// It returns the file's absolute path. The file is not executable: envd creates every file 0666.
func (s *SandboxClient) WriteFile(ctx context.Context, path string, r io.Reader, user string) (string, error) {
	q := url.Values{"path": {path}}
	if user != "" {
		q.Set("username", user)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.base+"/files?"+q.Encode(), r)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("X-Access-Token", s.token)
	resp, err := s.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", responseError(resp)
	}
	var entries []struct {
		Path string `json:"path"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&entries); err != nil {
		return "", fmt.Errorf("e2b write file: bad response: %w", err)
	}
	if len(entries) != 1 {
		return "", fmt.Errorf("e2b write file: %d entries in the response, want 1", len(entries))
	}
	return entries[0].Path, nil
}

// write sends p to w, if there is a w and something to send.
func write(w io.Writer, p []byte) error {
	if w == nil || len(p) == 0 {
		return nil
	}
	_, err := w.Write(p)
	return err
}
