// Package terminal serves a shell over WebSocket, one way into the sandbox. Each connection gets
// its own shell on a pseudo-terminal: binary messages carry the terminal's bytes both ways, and a
// text message from the browser is the window's size, {"cols":80,"rows":24}.
package terminal

import (
	"encoding/json"
	"net/http"
	"os"
	"os/exec"

	"github.com/coder/websocket"
	"github.com/creack/pty"
)

// Handler serves a shell started in dir (empty: sandboxd's working directory).
func Handler(dir string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// shortcut: any origin may connect and there is no login, like the editor: the sandbox's URL
		// is the only secret. Check both once Goop's auth proxy sits in front of sandboxes.
		ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
		if err != nil {
			return // Accept answered already
		}
		defer ws.CloseNow()
		ws.SetReadLimit(1 << 20) // a large paste arrives as one message
		ctx := r.Context()

		shell := "sh"
		if _, err := exec.LookPath("bash"); err == nil {
			shell = "bash"
		}
		cmd := exec.Command(shell)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "TERM=xterm-256color")
		tty, err := pty.Start(cmd)
		if err != nil {
			ws.Close(websocket.StatusInternalError, "could not start a shell")
			return
		}
		defer func() {
			tty.Close() // hangs up whatever the shell left running
			cmd.Process.Kill()
			cmd.Wait()
		}()

		go func() {
			buf := make([]byte, 32<<10)
			for {
				n, err := tty.Read(buf)
				if n > 0 && ws.Write(ctx, websocket.MessageBinary, buf[:n]) != nil {
					return
				}
				if err != nil {
					ws.Close(websocket.StatusNormalClosure, "shell exited")
					return
				}
			}
		}()
		for {
			kind, data, err := ws.Read(ctx)
			if err != nil {
				return
			}
			if kind == websocket.MessageText {
				var size pty.Winsize
				if json.Unmarshal(data, &size) == nil {
					pty.Setsize(tty, &size)
				}
				continue
			}
			if _, err := tty.Write(data); err != nil {
				return
			}
		}
	})
}
