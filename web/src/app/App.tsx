import { useEffect, useRef, useState } from "react";
import WingMark, { type WingPose } from "../components/WingMark/WingMark";
import MockApps, {
  DECISIONS,
  type DecisionId,
} from "../features/apps/MockApps";
import { greeting } from "../features/apps/greeting";
import Takeout from "../features/takeout/Takeout";
import Terminal from "../features/terminal/Terminal";
import RepoIcon from "../features/threads/RepoIcon";
import StartComposer, { SIGN_IN } from "../features/threads/StartComposer";
import ThreadList from "../features/threads/ThreadList";
import ThreadView, {
  threadRepo,
  useThread,
} from "../features/threads/ThreadView";
import { api } from "../api/client";
import { motionStyles } from "../styles/motion";
import ThemeToggle from "./theme/ThemeToggle";
import useTheme from "./theme/useTheme";
import "./App.css";

// shortcut: /?signed-in stands in for a session, replace when the app has real auth.
const signedIn = new URLSearchParams(window.location.search).has("signed-in");

// The open thread is in the URL (?thread=<id>), so a reload and the back button keep it.
const threadInURL = () =>
  new URLSearchParams(window.location.search).get("thread");

const UNFOLD_TITLES = { terminal: "Terminal", takeout: "Takeout" };
type Unfold = keyof typeof UNFOLD_TITLES;

const STATUS: Record<WingPose, string> = {
  idle: "idle",
  working: "working",
  needs: "waiting on you",
  open: "showing what you opened",
};

export default function App() {
  const { theme, toggleTheme } = useTheme();
  const [threadId, setThreadId] = useState(threadInURL);
  const thread = useThread(threadId);
  const [unfolded, setUnfolded] = useState<Unfold | null>(null);
  const [prompt, setPrompt] = useState("");
  const [threadWorking, setThreadWorking] = useState(false);
  const [waiting, setWaiting] = useState<readonly DecisionId[]>(DECISIONS);
  const composerRef = useRef<HTMLDivElement>(null);
  // undefined until known, and when the check itself failed: only a plain "no" offers sign-in.
  const [connected, setConnected] = useState<boolean>();
  useEffect(() => {
    api
      .GET("/connect/{service}", { params: { path: { service: "github" } } })
      .then(({ data, response }) => {
        if (data) setConnected(true);
        else if (response.status === 404) setConnected(false);
      })
      .catch(() => {});
  }, []);

  const view = threadId ? "thread" : (unfolded ?? "home");
  // shortcut: with canned apps the build is always running, derive from real app state later.
  const pose: WingPose =
    view === "thread" && threadWorking
      ? "working"
      : view !== "home"
        ? "open"
      : !signedIn
        ? "idle"
        : waiting.length > 0
          ? "needs"
          : "working";
  const repo = threadRepo(thread);

  useEffect(() => {
    const follow = () => setThreadId(threadInURL());
    window.addEventListener("popstate", follow);
    return () => window.removeEventListener("popstate", follow);
  }, []);

  function openThread(id: string | null) {
    const url = new URL(window.location.href);
    if (id) url.searchParams.set("thread", id);
    else url.searchParams.delete("thread");
    window.history.pushState(null, "", url);
    setThreadId(id);
  }

  // Coming back home, the composer is ready to type in.
  useEffect(() => {
    if (view === "home") {
      composerRef.current
        ?.querySelector("textarea")
        ?.focus({ preventScroll: true });
    }
  }, [view]);

  // shortcut: keyword triggers, replace when intents are routed server-side.
  function unfoldFor(text: string) {
    const target = (["terminal", "takeout"] as const).find((word) =>
      new RegExp(`\\b${word}\\b`, "i").test(text),
    );
    if (!target) return false;
    setPrompt(text);
    setUnfolded(target);
    return true;
  }

  function returnHome() {
    setUnfolded(null);
    if (threadId) openThread(null);
  }

  return (
    <main className="app-shell" style={motionStyles} data-view={view}>
      <header className="app-header">
        <button
          type="button"
          className="app-home"
          aria-label="Goop home"
          title="Goop home"
          onClick={returnHome}
        >
          <WingMark pose={pose} />
          <span className="app-wordmark">goop</span>
        </button>
        <span className="visually-hidden" role="status">
          goop is {STATUS[pose]}
        </span>
        <span className="app-crumb">
          {unfolded && !threadId && `/ ${UNFOLD_TITLES[unfolded]}`}
          {repo && (
            <>
              / <RepoIcon /> <span>{repo}</span>
            </>
          )}
        </span>
        {view !== "home" && view !== "thread" && (
          <button type="button" className="app-fold" onClick={returnHome}>
            Fold back
          </button>
        )}
        <ThemeToggle theme={theme} onToggle={toggleTheme} />
        {connected === false && (
          <a className="app-fold" href={SIGN_IN}>
            Sign in
          </a>
        )}
      </header>
      {view === "home" && (
        <div className="home-introduction">
          {signedIn ? (
            <>
              <h1>{greeting(waiting.length, new Date().getHours())}</h1>
              <p>
                {[
                  waiting.includes("pr") && "1 pull request",
                  waiting.includes("expense") && "1 expense",
                  "1 build running",
                  "12 emails read",
                ]
                  .filter(Boolean)
                  .join(" · ")}
              </p>
            </>
          ) : (
            <>
              <h1>What should we build?</h1>
              <p>goop works in a sandbox of its own, on the repo you pick.</p>
            </>
          )}
        </div>
      )}
      {view === "thread" && <ThreadView thread={thread} onWorking={setThreadWorking} />}
      {/* Hidden rather than unmounted while unfolded, so a draft survives. */}
      <div
        ref={composerRef}
        className="chat-composer-container"
        hidden={view !== "home"}
      >
        <StartComposer
          connected={connected}
          onPrompt={unfoldFor}
          onStarted={openThread}
        />
      </div>
      {view === "terminal" && (
        <div className="unfold-card">
          <Terminal onClose={returnHome} />
        </div>
      )}
      {view === "takeout" && (
        <div className="unfold-card">
          <Takeout prompt={prompt} />
        </div>
      )}
      {signedIn && view === "home" && <ThreadList onOpen={openThread} />}
      {signedIn && view !== "thread" && (
        <MockApps
          waiting={waiting}
          onResolve={(id) =>
            setWaiting((current) => current.filter((other) => other !== id))
          }
          folded={unfolded !== null}
          onFold={() => setUnfolded(null)}
          onWatchBuild={
            unfolded === "terminal" ? undefined : () => setUnfolded("terminal")
          }
        />
      )}
    </main>
  );
}
