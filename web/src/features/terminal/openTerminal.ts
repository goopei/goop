import { FitAddon } from "@xterm/addon-fit";
import { Terminal } from "@xterm/xterm";
import "@xterm/xterm/css/xterm.css";
import { api } from "../../api/client";

/**
 * Opens a shell in the sandbox inside container, which sets the terminal's size and colours, and
 * returns a function that closes it. It asks the API where the sandbox's terminal is, which also
 * resumes a paused sandbox, and waits while the sandbox is starting. onClose runs when the shell
 * exits, the connection drops, or the sandbox cannot be opened; call openTerminal again to reconnect.
 */
export function openTerminal(
  container: HTMLElement,
  sandboxId: string,
  onClose?: () => void,
): () => void {
  const style = getComputedStyle(container);
  const terminal = new Terminal({
    cursorBlink: true,
    fontFamily: style.fontFamily,
    theme: { background: style.backgroundColor, foreground: style.color, cursor: style.color },
  });
  const fit = new FitAddon();
  terminal.loadAddon(fit);
  terminal.open(container);

  const encoder = new TextEncoder();
  let socket: WebSocket | undefined;
  let retry = 0;
  let closed = false;
  // Bytes are binary messages both ways; a text message is the window's size.
  const send = (message: string | Uint8Array<ArrayBuffer>) => {
    if (socket?.readyState === WebSocket.OPEN) socket.send(message);
  };
  const sendSize = () => send(JSON.stringify({ cols: terminal.cols, rows: terminal.rows }));
  const note = (text: string) => terminal.write(`\r\x1b[2K\x1b[2m${text}\x1b[0m`);
  terminal.onData((data) => send(encoder.encode(data)));
  terminal.onResize(sendSize);

  async function connect() {
    const { data, error, response } = await api.GET("/sandboxes/{id}/terminal", {
      params: { path: { id: sandboxId } },
    });
    if (closed) return;
    if (response.status === 503) {
      // Still starting: the detail says what the sandbox is doing.
      note(error?.detail ?? "Starting the sandbox…");
      retry = window.setTimeout(connect, 2000);
      return;
    }
    if (!data) {
      note(error?.detail ?? `Could not open the sandbox (${response.status}).`);
      onClose?.();
      return;
    }
    note("");
    socket = new WebSocket(data.url);
    socket.binaryType = "arraybuffer";
    socket.onopen = () => {
      sendSize();
      terminal.focus();
    };
    socket.onmessage = (event) => terminal.write(new Uint8Array(event.data));
    socket.onclose = () => {
      terminal.write("\r\n\x1b[2m[disconnected]\x1b[0m\r\n");
      onClose?.();
    };
  }
  connect().catch((e) => {
    if (closed) return;
    note(e instanceof Error ? e.message : String(e));
    onClose?.();
  });

  const observer = new ResizeObserver(() => fit.fit());
  observer.observe(container);

  return () => {
    observer.disconnect();
    closed = true;
    clearTimeout(retry);
    if (socket) socket.onclose = null;
    socket?.close();
    terminal.dispose();
  };
}
