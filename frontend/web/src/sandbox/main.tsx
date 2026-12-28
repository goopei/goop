import { useEffect, useRef, useState, type FormEvent } from "react";
import { createRoot } from "react-dom/client";
import ThemeToggle from "../app/theme/ThemeToggle";
import useTheme from "../app/theme/useTheme";
import {
  HttpError,
  createSandbox,
  exec,
  getGitHubAccount,
  getSandbox,
} from "./api";
import "../styles/theme.css";
import "../styles/global.css";
import "./sandbox.css";

type Phase = "idle" | "starting" | "running" | "stopped" | "failed";
type Entry = {
  kind: "command" | "stdout" | "stderr" | "exit" | "error";
  text: string;
};

const statusText: Record<Phase, string> = {
  idle: "No sandbox yet.",
  starting: "Starting…",
  running: "Running",
  stopped: "Sandbox stopped.",
  failed: "Sandbox setup failed.",
};
// The backend's steps while a sandbox is starting.
const stepText: Record<string, string> = {
  preparing: "Reading the devcontainer…",
  building: "Building the devcontainer…",
  creating: "Creating sandbox…",
  bootstrapping: "Cloning repository…",
};
const message = (error: unknown) =>
  error instanceof Error ? error.message : String(error);

// The sandbox needs the user's GitHub sign-in, so the page asks for it before anything else.
function SignInGate() {
  const { theme, toggleTheme } = useTheme();
  // undefined: still checking; null: not signed in.
  const [account, setAccount] = useState<string | null>();
  const [error, setError] = useState("");

  useEffect(() => {
    getGitHubAccount().then(setAccount, (e) => setError(message(e)));
  }, []);

  if (account) return <Sandbox account={account} />;
  return (
    <main className="sandbox">
      <ThemeToggle theme={theme} onToggle={toggleTheme} />
      <header className="sandbox-header">
        <h1>
          <a href="/" aria-label="Goop home">goop</a> <span>/ sandbox</span>
        </h1>
        <p role="status">
          {account === null
            ? "Sign in to GitHub to use a sandbox."
            : error
              ? ""
              : "Checking sign-in…"}
        </p>
        {account === null && (
          <a
            className="sandbox-button"
            href="/api/connect/github/start?return_to=/sandbox.html"
          >
            Sign in with GitHub
          </a>
        )}
      </header>
      {error && <p className="sandbox-alert" role="alert">{error}</p>}
    </main>
  );
}

function Sandbox({ account }: { account: string }) {
  const { theme, toggleTheme } = useTheme();
  const [phase, setPhase] = useState<Phase>("idle");
  const [id, setId] = useState<string | null>(null);
  const [repository, setRepository] = useState("");
  const [step, setStep] = useState("");
  const [error, setError] = useState("");
  const [command, setCommand] = useState("");
  const [busy, setBusy] = useState(false);
  // shortcut: the log grows without bound and re-renders per chunk, cap or virtualise it when commands print megabytes
  const [entries, setEntries] = useState<Entry[]>([]);
  const input = useRef<HTMLInputElement>(null);
  const createButton = useRef<HTMLButtonElement>(null);
  const log = useRef<HTMLDivElement>(null);
  const atBottom = useRef(true);

  const append = (entry: Entry) => setEntries((all) => [...all, entry]);

  async function create() {
    if (phase === "starting") return;
    setPhase("starting");
    setError("");
    setId(null);
    setStep("");
    setEntries([]);
    try {
      setId(await createSandbox(repository.trim()));
    } catch (e) {
      setPhase("idle");
      setError(message(e));
    }
  }

  // Poll quickly until the sandbox is up, then slowly to notice it expiring.
  useEffect(() => {
    if (!id || phase !== "starting" && phase !== "running") return;
    let cancelled = false;
    let timer = 0;
    const delay = phase === "starting" ? 1000 : 5000;
    async function poll() {
      try {
        const { status, error } = await getSandbox(id!);
        if (cancelled) return;
        setError(status === "failed" ? (error ?? "") : "");
        setStep(status);
        if (status === "running" || status === "stopped" || status === "failed")
          setPhase(status);
      } catch (e) {
        if (cancelled) return;
        setError(message(e));
      }
      timer = window.setTimeout(poll, delay);
    }
    if (phase === "starting") poll();
    else timer = window.setTimeout(poll, delay);
    return () => {
      cancelled = true;
      clearTimeout(timer);
    };
  }, [id, phase]);

  async function run(event: FormEvent) {
    event.preventDefault();
    const text = command.trim();
    if (!text || !id || busy) return;
    setCommand("");
    setBusy(true);
    atBottom.current = true;
    append({ kind: "command", text });
    try {
      await exec(id, text, (e) => {
        if (e.type === "exit") append({ kind: "exit", text: `exit ${e.exitCode}` });
        else if (e.type === "error") append({ kind: "error", text: e.message });
        else append({ kind: e.type, text: e.text });
      });
    } catch (e) {
      if (e instanceof HttpError && e.status === 404) setPhase("stopped");
      else append({ kind: "error", text: message(e) });
    } finally {
      setBusy(false);
    }
  }

  // Keyboard focus follows the one control that can act next.
  useEffect(() => {
    if (phase === "running" && !busy) input.current?.focus();
    if (phase === "stopped" || phase === "failed") createButton.current?.focus();
  }, [phase, busy]);

  useEffect(() => {
    if (atBottom.current && log.current)
      log.current.scrollTop = log.current.scrollHeight;
  }, [entries]);

  return (
    <main className="sandbox">
      <ThemeToggle theme={theme} onToggle={toggleTheme} />
      <header className="sandbox-header">
        <h1>
          <a href="/" aria-label="Goop home">goop</a> <span>/ sandbox</span>
        </h1>
        <p role="status">
          {(phase === "starting" && stepText[step]) || statusText[phase]}
          {phase === "running" && id && <code> · {id}</code>}
          <span className="sandbox-account"> · GitHub: {account}</span>
        </p>
        {phase !== "running" && (
          <label className="sandbox-repository">
            Repository (optional)
            <input
              value={repository}
              onChange={(e) => setRepository(e.target.value)}
              disabled={phase === "starting"}
              autoComplete="off"
              autoCapitalize="off"
              spellCheck={false}
              placeholder="owner/name"
            />
          </label>
        )}
        {phase !== "running" && (
          <button
            ref={createButton}
            type="button"
            className="sandbox-button"
            aria-disabled={phase === "starting"}
            onClick={create}
          >
            {phase === "stopped" || phase === "failed" ? "Open again" : "Open sandbox"}
          </button>
        )}
      </header>
      {error && <p className="sandbox-alert" role="alert">{error}</p>}
      <div
        ref={log}
        className="sandbox-log"
        role="log"
        aria-label="Command output"
        tabIndex={0}
        onScroll={(e) => {
          const el = e.currentTarget;
          atBottom.current = el.scrollHeight - el.scrollTop - el.clientHeight < 8;
        }}
      >
        {entries.map((entry, i) => (
          <span key={i} className={`sandbox-${entry.kind}`}>
            {entry.kind === "stderr" && entries[i - 1]?.kind !== "stderr" && (
              <span className="sandbox-sr">stderr: </span>
            )}
            {entry.kind === "error" && <span className="sandbox-sr">error: </span>}
            {entry.text}
          </span>
        ))}
      </div>
      {phase === "running" && (
        <form className="sandbox-form" onSubmit={run}>
          <label htmlFor="sandbox-command">Command</label>
          <input
            ref={input}
            id="sandbox-command"
            value={command}
            onChange={(e) => setCommand(e.target.value)}
            disabled={busy}
            autoComplete="off"
            autoCapitalize="off"
            spellCheck={false}
            placeholder={busy ? "Running…" : "ls -la"}
          />
          <button type="submit" className="sandbox-button" disabled={busy}>
            Run
          </button>
        </form>
      )}
    </main>
  );
}

createRoot(document.getElementById("root")!).render(<SignInGate />);
