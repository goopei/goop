import { useRef, useState } from "react";
import { api } from "../../api/client";
import ChatComposer from "../chat/ChatComposer/ChatComposer";
import RepoPicker from "./RepoPicker";
import "./threads.css";

type StartComposerProps = {
  // Whether GitHub is connected; undefined while that is not known.
  connected: boolean | undefined;
  // Returns true when the prompt was handled elsewhere and nothing should start.
  onPrompt?: (text: string) => boolean;
  onStarted: (threadId: string) => void;
};

const REMEMBERED = "goop.repo";
// What was typed before signing in, so it is still there after the trip to GitHub.
const DRAFT = "goop.draft";
export const SIGN_IN = "/api/connect/github/start?return_to=/";

// The home composer: a prompt and the repo it is about start a thread.
export default function StartComposer({
  connected,
  onPrompt,
  onStarted,
}: StartComposerProps) {
  const [repo, setRepo] = useState(() => localStorage.getItem(REMEMBERED) ?? "");
  const [problem, setProblem] = useState("");
  const [asking, setAsking] = useState(false);
  const ref = useRef<HTMLDivElement>(null);

  function choose(next: string) {
    setRepo(next);
    setProblem("");
    // The next prompt starts on the repo used last.
    localStorage.setItem(REMEMBERED, next);
    ref.current?.querySelector("textarea")?.focus({ preventScroll: true });
  }

  async function start(text: string) {
    if (!text) return false;
    if (onPrompt?.(text)) return true;
    if (connected === false) {
      sessionStorage.setItem(DRAFT, text);
      setAsking(true);
      return false;
    }
    if (!repo) {
      setProblem("Pick a repo first.");
      return false;
    }
    setProblem("");
    const created = await api
      .POST("/threads", {
        // shortcut: the one kind there is; choose it once there are more.
        body: { kind: "investigate", inputs: { repo, prompt: text } },
      })
      .catch(() => null);
    if (created?.data) {
      sessionStorage.removeItem(DRAFT);
      onStarted(created.data.id);
    }
    else setProblem("That did not work. Try again.");
    return Boolean(created?.data);
  }

  return (
    <div ref={ref}>
      <ChatComposer
        animatePlaceholder={false}
        placeholder="Describe a change, or ask about the code"
        initialMessage={sessionStorage.getItem(DRAFT) ?? ""}
        leading={
          // Signed out the composer is bare until a prompt is sent; a returning browser keeps its chip while the check runs.
          connected === false ? (
            asking && (
              <div className="sign-in-ask">
                <p>
                  <strong>Sign in to start this.</strong> goop needs GitHub to
                  read the repo and open a pull request.
                </p>
                <a href={SIGN_IN}>Continue with GitHub</a>
              </div>
            )
          ) : (
            (connected || repo) && <RepoPicker repo={repo} onChange={choose} />
          )
        }
        // shortcut: attached files are dropped, send them once threads take files.
        onSubmit={({ text }) => start(text)}
      />
      {problem && (
        <p className="start-problem" role="alert">
          {problem}
        </p>
      )}
    </div>
  );
}
