// A page for trying the chat against any ACP v2 agent, with no sandbox or thread: /acp.html.
// For a local acpd, see "A real agent, locally" in sandbox/acpd/README.md.
import { useState, type FormEvent } from "react";
import { createRoot } from "react-dom/client";
import ThemeToggle from "../app/theme/ThemeToggle";
import useTheme from "../app/theme/useTheme";
import AcpChat from "../features/acp/AcpChat";
import "../styles/theme.css";
import "../styles/global.css";
import "../sandbox/sandbox.css";
import "./acp.css";

// The page's address holds what it is connected to, so a reload resumes the same session.
const FIELDS = [
  { name: "url", label: "Agent URL", initial: "ws://127.0.0.1:3901/acp" },
  { name: "cwd", label: "Working directory", initial: "/tmp" },
  { name: "engine", label: "Engine (acpd: claude or codex)", initial: "claude" },
  { name: "session", label: "Session to resume (optional)", initial: "" },
] as const;

function AcpPage() {
  const { theme, toggleTheme } = useTheme();
  const [query, setQuery] = useState(() => new URLSearchParams(window.location.search));
  const url = query.get("url");

  function go(next: URLSearchParams) {
    window.history.replaceState(null, "", `?${next}`);
    setQuery(next);
  }
  function connect(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const next = new URLSearchParams();
    new FormData(event.currentTarget).forEach((value, name) => {
      if (value) next.set(name, String(value));
    });
    go(next);
  }
  const engine = query.get("engine");

  return (
    <main className="sandbox acp-page">
      <ThemeToggle theme={theme} onToggle={toggleTheme} />
      <header className="sandbox-header">
        <h1>
          <a href="/" aria-label="Goop home">goop</a> <span>/ acp chat</span>
        </h1>
        {url && (
          <button type="button" className="sandbox-button" onClick={() => go(new URLSearchParams())}>
            Disconnect
          </button>
        )}
      </header>
      {url ? (
        <AcpChat
          url={url}
          cwd={query.get("cwd") ?? "/tmp"}
          sessionId={query.get("session") ?? undefined}
          // acpd's way to choose an engine (sandbox/acpd/src/meta.ts); other agents ignore it.
          sessionMeta={engine ? { goop: { engine } } : undefined}
          onSession={(session) => {
            if (query.get("session") === session) return;
            const next = new URLSearchParams(query);
            next.set("session", session);
            window.history.replaceState(null, "", `?${next}`);
          }}
        />
      ) : (
        <form className="acp-connect" onSubmit={connect}>
          {FIELDS.map(({ name, label, initial }) => (
            <label key={name}>
              {label}
              <input name={name} defaultValue={initial} autoComplete="off" spellCheck={false} />
            </label>
          ))}
          <button type="submit" className="sandbox-button">Connect</button>
        </form>
      )}
    </main>
  );
}

createRoot(document.getElementById("root")!).render(<AcpPage />);
