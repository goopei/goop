import { useEffect, useState } from "react";
import { api } from "../../api/client";
import type { components } from "../../../../server/api-server/client/schema";
import AcpChat, { ChatHeader } from "../acp/AcpChat";
import AppButton from "../apps/AppList/AppButton";
import Terminal from "../terminal/Terminal";
import RepoIcon from "./RepoIcon";
import useSandboxAgent from "./useSandboxAgent";
import "./threads.css";

export type Thread = components["schemas"]["ThreadGetResponse"];

// The thread with this id: undefined while it loads, null when it cannot be had.
export function useThread(id: string | null) {
  const [thread, setThread] = useState<Thread | null>();
  useEffect(() => {
    setThread(undefined);
    if (!id) return;
    let current = true;
    api
      .GET("/threads/{id}", { params: { path: { id } } })
      .then(({ data }) => current && setThread(data ?? null))
      .catch(() => current && setThread(null));
    return () => {
      current = false;
    };
  }, [id]);
  return thread;
}

// A thread's data belongs to its kind; an investigation's is the repo and the question.
export function threadRepo(thread: Thread | null | undefined) {
  return typeof thread?.data.repo === "string" ? thread.data.repo : "";
}

// acpd lists the sessions it is running in `initialize` (sandbox/acpd/src/meta.ts, InitializeMeta).
// shortcut: the sandbox's first session is the thread's, as a thread has a sandbox of its own; keep
// the session id on the thread once threads can be updated.
function threadSession(initialized: { _meta?: Record<string, unknown> | null }) {
  const goop = initialized._meta?.goop as { sessions?: { sessionId?: unknown }[] } | undefined;
  const id = goop?.sessions?.[0]?.sessionId;
  return typeof id === "string" ? id : undefined;
}

// shortcut: always Claude; choose the engine once the composer offers one.
const SESSION_META = { goop: { engine: "claude" } };

// The header's title: the thread's, else the prompt's first line, cut short.
function threadTitle(thread: Thread, prompt: string) {
  if (thread.title) return thread.title;
  const line = prompt.trim().split("\n")[0] ?? "";
  return line.length > 80 ? `${line.slice(0, 79)}…` : line;
}

type ThreadViewProps = {
  thread: Thread | null | undefined;
  // Told whether goop is busy on the thread, including the wait for its first reply.
  onWorking?: (working: boolean) => void;
};

// An opened thread: the agent's chat in the unfold card (see "V2 · Agent chat" in Paper).
export default function ThreadView({ thread, onWorking }: ThreadViewProps) {
  const prompt = typeof thread?.data.prompt === "string" ? thread.data.prompt : "";
  const repo = threadRepo(thread);
  const branch = typeof thread?.data.branch === "string" ? thread.data.branch : "";
  const sandbox = useSandboxAgent(thread?.id, repo);
  // Remounting the chat opens its session again.
  const [attempt, setAttempt] = useState(0);
  const [terminal, setTerminal] = useState(false);
  const title = thread ? threadTitle(thread, prompt) : "Thread";
  const meta = [repo, branch].filter(Boolean).join(" · ");

  const failure = (message: string, retry?: () => void) => (
    <>
      <ChatHeader title={title} meta={thread ? meta : undefined} status={retry && { text: "Stopped" }} />
      <div className="thread-failed" role="alert">
        <p>{message}</p>
        {retry && (
          <AppButton variant="primary" onClick={retry}>
            Try again
          </AppButton>
        )}
      </div>
    </>
  );

  return (
    <section className="unfold-card thread-card" aria-busy={thread === undefined}>
      {thread === null
        ? failure("This thread could not be opened.")
        : thread &&
          (sandbox.failed ? (
            failure(`goop couldn't open ${repo || "this repo"}.`, sandbox.retry)
          ) : (
            <>
              {terminal && <Terminal onClose={() => setTerminal(false)} />}
              {/* Hidden rather than unmounted, so the session stays open behind the terminal. */}
              <div className="thread-chat" hidden={terminal}>
                <AcpChat
                  key={attempt}
                  title={title}
                  meta={meta}
                  // Mounted before the sandbox is up, so one row stands for the whole wait.
                  url={sandbox.agent?.url}
                  cwd={sandbox.agent?.dir ?? ""}
                  resolveSession={threadSession}
                  sessionMeta={SESSION_META}
                  firstPrompt={prompt}
                  waiting={{
                    opening: (
                      <>
                        <RepoIcon /> Opening {repo}
                      </>
                    ),
                    running: "Reading the code",
                  }}
                  onWorking={onWorking}
                  onRetry={() => setAttempt((n) => n + 1)}
                  onOpenTerminal={() => setTerminal(true)}
                  // The repo the thread works in, where the home page's composer has its picker.
                  composerLeading={
                    repo && (
                      <span className="repo-chip repo-chip-fixed">
                        <RepoIcon />
                        {repo}
                      </span>
                    )
                  }
                />
              </div>
            </>
          ))}
    </section>
  );
}
