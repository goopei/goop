package terminal

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestShellRoundTrip(t *testing.T) {
	srv := httptest.NewServer(Handler(t.TempDir()))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ws, _, err := websocket.Dial(ctx, srv.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.CloseNow()

	ws.Write(ctx, websocket.MessageText, []byte(`{"cols":40,"rows":10}`))
	// The sum appears only in output, never in the echoed input.
	ws.Write(ctx, websocket.MessageBinary, []byte("echo sum-$((20+22)); stty size; exit\n"))
	var out strings.Builder
	for {
		_, data, err := ws.Read(ctx)
		if err != nil {
			break // the shell exited and the server closed
		}
		out.Write(data)
	}
	for _, want := range []string{"sum-42", "10 40"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, out.String())
		}
	}
}
