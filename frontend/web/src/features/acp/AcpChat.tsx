import { useEffect, useRef, useState, type ReactNode } from "react";
import Markdown from "react-markdown";
import AppButton from "../apps/AppList/AppButton";
import ChatComposer from "../chat/ChatComposer/ChatComposer";
import { awaitingReply, summarizeTools, toTurns, type Tool, type Turn } from "./timeline";
import useAcpSession, { type AcpSessionOptions } from "./useAcpSession";
import "./AcpChat.css";

// Why a session went idle, when that is worth a line: finishing and being stopped are not.
const QUIET_STOPS = ["", "end_turn", "cancelled"];
const RUNNING = ["pending", "in_progress"];
// How long the wait can go before the chat says the first reply is slow.
const SLOW_MS = 15_000;
const WAITING = { opening: "Connecting to the agent", running: "Thinking" };
// A prompt over about this many lines is clamped behind "Show all".
const LONG_LINES = 3;
const LINE_CHARS = 72;

type AcpChatProps = AcpSessionOptions & {
  // With a title the chat has a header: the title, `meta` in mono, the agent's status and the
  // Sandbox toggle. Without one it is only the conversation and the composer.
  title?: ReactNode;
  meta?: string;
  // Told the session's id once it has one, for a page that wants to come back to it.
  onSession?: (sessionId: string) => void;
  // What the work line says while there is nothing from the agent yet: before the prompt is sent, then after.
  waiting?: { opening: ReactNode; running: ReactNode };
  // Told whether the agent is busy (waiting on it counts), for a page that shows it elsewhere.
  onWorking?: (working: boolean) => void;
  // Offered with a connection error, to open the chat again.
  onRetry?: () => void;
  // Shown in the sandbox pane as "Open terminal".
  onOpenTerminal?: () => void;
  // The start of the composer's bar, as on the home page, where the repo picker sits.
  composerLeading?: ReactNode;
};

// The moving bar on work under way; it says nothing a reader needs.
const Progress = () => <span className="acp-progress" aria-hidden="true" />;

const isLong = (text: string) =>
  text.split("\n").reduce((lines, line) => lines + Math.max(1, Math.ceil(line.length / LINE_CHARS)), 0) >
  LONG_LINES;
const seconds = (ms: number) =>
  ms < 60_000
    ? `${(ms / 1000).toFixed(1)}s`
    : `${Math.floor(ms / 60_000)}m ${String(Math.round((ms % 60_000) / 1000)).padStart(2, "0")}s`;
// How long a set of calls took, when this page watched it happen (a replay arrives all at once).
function duration(list: Tool[]) {
  const ms =
    Math.max(...list.map((tool) => tool.ended ?? 0)) - Math.min(...list.map((tool) => tool.started ?? Infinity));
  return ms >= 100 ? seconds(ms) : "";
}

// The first sentence or two of an answer, plain, to recap it in the Earlier menu.
function gist(text: string) {
  let out = "";
  for (const sentence of text.replace(/[*_`#>]/g, "").split(/(?<=[.!?])\s/)) {
    out = out ? `${out} ${sentence}` : sentence;
    if (out.length >= 60) break;
  }
  return out.slice(0, 160);
}

// The card's header strip; ThreadView shows it on its own when there is no chat to show.
export function ChatHeader({
  title,
  meta,
  status,
  children,
}: {
  title: ReactNode;
  meta?: string;
  status?: { text: ReactNode; tone?: "live" | "you" };
  children?: ReactNode;
}) {
  return (
    <header className="acp-head">
      <h2>{title}</h2>
      {meta && <span className="acp-head-meta">{meta}</span>}
      {status && (
        <span className="acp-head-status" data-tone={status.tone}>
          {status.text}
          {status.tone === "live" && <i aria-hidden="true" />}
        </span>
      )}
      {children}
    </header>
  );
}

/**
 * A chat with any ACP v2 agent, one exchange at a time: the latest prompt, what the agent is doing
 * for it, and its answer. Earlier exchanges are a menu away; a reader asks again rather than scrolls.
 */
export default function AcpChat({
  title,
  meta,
  onSession,
  waiting = WAITING,
  onWorking,
  onRetry,
  onOpenTerminal,
  composerLeading,
  ...options
}: AcpChatProps) {
  const timeline = useAcpSession(options);
  const { items, state, stopReason, status, sessionId, error, send, cancel } = timeline;
  const awaiting = awaitingReply(timeline, status, error, options.firstPrompt);
  const working = awaiting || state === "running";
  const [slow, setSlow] = useState(false);
  const [sandbox, setSandbox] = useState(false);
  const [menu, setMenu] = useState(false);
  // An earlier exchange being looked at, or null for the latest.
  const [viewing, setViewing] = useState<number | null>(null);
  const end = useRef<HTMLDivElement>(null);
  // Follow new output only while the reader is at the bottom, so scrolling up to read stays put.
  const atEnd = useRef(true);

  const turns = toTurns(items);
  const latest = turns.length - 1;
  const index = viewing ?? latest;
  const turn = turns[index];
  const live = working && index === latest;
  const waitingText = status === "connecting" ? waiting.opening : waiting.running;
  const tools = items.filter((item): item is Tool => item.kind === "tool");

  const problem =
    error ||
    (state === "idle" && !QUIET_STOPS.includes(stopReason ?? "") ? `The agent stopped: ${stopReason}.` : "");
  const headStatus = problem
    ? { text: "Stopped" }
    : state === "requires_action"
      ? { text: "Waiting on you", tone: "you" as const }
      : working
        ? { text: waitingText, tone: "live" as const }
        : items.length
          ? { text: "Done" }
          : undefined;

  // The page remounts per exchange (key={index}), so the end marker is watched afresh.
  useEffect(() => {
    if (!end.current) return;
    atEnd.current = true;
    const watcher = new IntersectionObserver(([entry]) => {
      atEnd.current = Boolean(entry?.isIntersecting);
    });
    watcher.observe(end.current);
    return () => watcher.disconnect();
  }, [index]);
  useEffect(() => {
    if (atEnd.current) end.current?.scrollIntoView({ block: "end" });
  }, [items]);
  // A new exchange brings the reader back to the latest.
  useEffect(() => {
    setViewing(null);
    setMenu(false);
  }, [turns.length]);
  useEffect(() => {
    if (sessionId) onSession?.(sessionId);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- only a new session is news
  }, [sessionId]);
  useEffect(() => {
    setSlow(false);
    if (!awaiting) return;
    const timer = setTimeout(() => setSlow(true), SLOW_MS);
    return () => clearTimeout(timer);
  }, [awaiting]);
  useEffect(() => {
    onWorking?.(working);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- only a change is news
  }, [working]);
  // eslint-disable-next-line react-hooks/exhaustive-deps -- once, on leaving
  useEffect(() => () => onWorking?.(false), []);

  return (
    <div className="acp-chat" data-sandbox={sandbox || undefined}>
      {title !== undefined && (
        <ChatHeader title={title} meta={meta} status={headStatus}>
          <button
            type="button"
            className="acp-sandbox-toggle"
            aria-pressed={sandbox}
            onClick={() => setSandbox((open) => !open)}
          >
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <path d="M4 17l6-5-6-5M12 19h8" />
            </svg>
            Sandbox
          </button>
        </ChatHeader>
      )}
      <div className="acp-body">
        <div className="acp-main">
          {latest > 0 && (
            <nav className="acp-bar" aria-label="Earlier in this thread">
              <button type="button" className="acp-pill" aria-expanded={menu} onClick={() => setMenu(!menu)}>
                Earlier · {latest}
              </button>
              {viewing !== null && (
                <button type="button" className="acp-pill" onClick={() => setViewing(null)}>
                  Back to latest
                </button>
              )}
              {menu && (
                <ol className="acp-menu">
                  {turns.slice(0, -1).map((each, i) => (
                    <li key={each.id}>
                      <button
                        type="button"
                        aria-current={i === viewing || undefined}
                        onClick={() => {
                          setViewing(i);
                          setMenu(false);
                        }}
                      >
                        <strong>{each.question || "Before your first message"}</strong>
                        {each.answer && <span>{gist(each.answer)}</span>}
                      </button>
                    </li>
                  ))}
                </ol>
              )}
            </nav>
          )}
          <div className="acp-scroll" key={index}>
            <div
              className="acp-page"
              role="log"
              aria-label={viewing === null ? "Latest exchange" : "Earlier exchange"}
              aria-busy={live}
            >
              {turn?.question && <Question text={turn.question} />}
              {/* With the sandbox pane open, the steps are listed there instead. */}
              {turn && <Work turn={turn} live={live} waitingText={waitingText} steps={!sandbox} />}
              {!turn && live && (
                <p className="acp-work" data-live role="status">
                  <span>{waitingText}</span>
                  <Progress />
                </p>
              )}
              {live && slow && <p className="acp-note">The first reply in a new thread takes a little longer.</p>}
              {turn?.answer && (
                // While the agent still works, its last message may be a note on the way, not the answer.
                <div className="acp-answer" data-interim={live || undefined}>
                  <Markdown>{turn.answer}</Markdown>
                </div>
              )}
              {problem && index === latest && (
                <div className="acp-problem" role="alert">
                  <p>{problem}</p>
                  {error && onRetry && (
                    <AppButton variant="primary" onClick={onRetry}>
                      Try again
                    </AppButton>
                  )}
                </div>
              )}
              <div ref={end} />
            </div>
          </div>
          <div className="acp-composer">
            {state === "requires_action" && (
              // shortcut: useAcpSession does not take the agent's requests (the SDK answers them
              // "method not found"), so there is no question or options to show; render them here
              // once it hands over session/request_permission.
              <p className="acp-ask" role="status">
                <span>Question</span>
                <strong>It needs an answer this chat can’t show yet.</strong>
              </p>
            )}
            <ChatComposer
              animatePlaceholder={false}
              placeholder={state === "requires_action" ? "Or say something else" : "Ask a follow-up"}
              leading={composerLeading}
              busy={state === "running"}
              disabled={status !== "ready"}
              onStop={cancel}
              // shortcut: attached files are dropped; send them as content blocks once the agent
              // advertises that it takes them.
              onSubmit={({ text }) => (text ? send(text) : false)}
            />
          </div>
        </div>
        {sandbox && (
          <aside className="acp-pane" aria-label="In the sandbox">
            <div className="acp-pane-head">
              <h3>In the sandbox</h3>
              {onOpenTerminal && (
                <button type="button" className="acp-link" onClick={onOpenTerminal}>
                  Open terminal
                </button>
              )}
            </div>
            <div className="acp-pane-log">
              {tools.length === 0 && <p className="acp-pane-out">Nothing has run yet.</p>}
              {tools.map((tool) => (
                <div key={tool.id} className="acp-pane-entry">
                  <p>
                    <span aria-hidden="true">$ </span>
                    {tool.title}
                    {RUNNING.includes(tool.status) && <span aria-hidden="true"> ▍</span>}
                  </p>
                  {!RUNNING.includes(tool.status) && (
                    <p className="acp-pane-out">
                      {tool.status === "completed"
                        ? duration([tool])
                          ? `done in ${duration([tool])}`
                          : "done"
                        : tool.status.replace("_", " ")}
                    </p>
                  )}
                </div>
              ))}
            </div>
          </aside>
        )}
      </div>
    </div>
  );
}

// The prompt, quiet above its answer; a long one is clamped with "Show all" (A2, A3).
function Question({ text }: { text: string }) {
  const [open, setOpen] = useState(false);
  const long = isLong(text);
  return (
    <div className="acp-question" data-clamped={(long && !open) || undefined}>
      <p>
        <span className="visually-hidden">You asked: </span>
        {text}
      </p>
      {/* shortcut: attachment chips go here; the composer drops files until the agent takes them. */}
      {long && (
        <button type="button" aria-expanded={open} onClick={() => setOpen(!open)}>
          {open ? "Show less" : "Show all"}
        </button>
      )}
    </div>
  );
}

// What the agent is doing for an exchange: one live line while it works, then a summary that
// opens the steps (unless `steps` is off, as when the sandbox pane lists them).
function Work({ turn, live, waitingText, steps }: { turn: Turn; live: boolean; waitingText: ReactNode; steps: boolean }) {
  const tools = turn.work.filter((item): item is Tool => item.kind === "tool");
  if (live) {
    const current = [...tools].reverse().find((tool) => RUNNING.includes(tool.status));
    return (
      <p className="acp-work" data-live role="status">
        <span>{current?.title ?? waitingText}</span>
        <Progress />
        {tools.length > 0 && <span className="acp-work-count">{tools.length} steps</span>}
      </p>
    );
  }
  if (!turn.work.length || !steps) return null;
  const failed = tools.filter((tool) => tool.status === "failed").length;
  return (
    <details className="acp-work">
      <summary>
        {[summarizeTools(tools) || "Notes", failed && `${failed} failed`, tools.length > 0 && duration(tools)]
          .filter(Boolean)
          .join(" · ")}
      </summary>
      <ol>
        {turn.work.map((item) =>
          item.kind === "tool" ? (
            <li key={item.id} className="acp-step" data-status={item.status}>
              <span aria-hidden="true">{item.status === "failed" ? "✕" : RUNNING.includes(item.status) ? "·" : "✓"}</span>
              <span className="acp-step-title">{item.title}</span>
              <span className="acp-step-time">
                {item.status === "completed" ? duration([item]) : item.status.replace("_", " ")}
              </span>
            </li>
          ) : (
            <li key={item.id} className="acp-step-note">
              {item.text}
            </li>
          ),
        )}
      </ol>
    </details>
  );
}
