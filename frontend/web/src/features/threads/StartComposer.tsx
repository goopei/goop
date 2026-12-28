import { useRef, useState } from "react";
import { api } from "../../api/client";
import ChatComposer from "../chat/ChatComposer/ChatComposer";
import RepoPicker from "./RepoPicker";
import "./threads.css";

type StartComposerProps = {
  // Returns true when the prompt was handled elsewhere and nothing should start.
  onPrompt?: (text: string) => boolean;
  onStarted: (threadId: string) => void;
};

const REMEMBERED = "goop.repo";

// The home composer: a prompt and the repo it is about start a thread.
export default function StartComposer({ onPrompt, onStarted }: StartComposerProps) {
  const [repo, setRepo] = useState(() => localStorage.getItem(REMEMBERED) ?? "");
  const [problem, setProblem] = useState("");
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
    if (created?.data) onStarted(created.data.id);
    else setProblem("That did not work. Try again.");
    return Boolean(created?.data);
  }

  return (
    <div ref={ref}>
      <ChatComposer
        animatePlaceholder={false}
        placeholder="Describe a change, or ask about the code"
        leading={<RepoPicker repo={repo} onChange={choose} />}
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
