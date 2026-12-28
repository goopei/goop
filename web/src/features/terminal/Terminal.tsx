import { useEffect, useRef, useState, type FormEvent } from "react";
import {
  runCommand,
  TERMINAL_CWD,
  TERMINAL_HOST,
  welcomeLines,
  type TerminalLine,
} from "./mockShell";
// For the shared return keycap.
import "../chat/ChatComposer/ChatComposer.css";
import "./Terminal.css";

type TerminalProps = { onClose: () => void };

// The sandbox shell, unfolded on the page; see "D · Terminal unfolded".
export default function Terminal({ onClose }: TerminalProps) {
  const [lines, setLines] = useState<TerminalLine[]>(welcomeLines);
  const [command, setCommand] = useState("");
  const inputRef = useRef<HTMLInputElement>(null);
  const outputRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    inputRef.current?.focus({ preventScroll: true });
  }, []);

  useEffect(() => {
    const output = outputRef.current;
    if (output) output.scrollTop = output.scrollHeight;
  }, [lines]);

  function submit(event: FormEvent) {
    event.preventDefault();
    const result = runCommand(command);
    setCommand("");
    if (result.exit) return onClose();
    if (result.clear) return setLines([]);
    setLines((current) => [
      ...current,
      { kind: "input", text: command },
      ...result.lines,
    ]);
  }

  return (
    <section
      className="terminal"
      aria-label={`Terminal on ${TERMINAL_HOST}`}
      onKeyDown={(event) => {
        if (event.key === "Escape") onClose();
      }}
    >
      <header className="terminal-header">
        <h1>{TERMINAL_HOST}</h1>
        <span>sandbox · main</span>
        <span className="terminal-status">
          Dark mode · step 3 of 5 <i aria-hidden="true" />
        </span>
      </header>
      <div
        ref={outputRef}
        className="terminal-output"
        role="log"
        onClick={() => {
          if (!window.getSelection()?.toString()) inputRef.current?.focus();
        }}
      >
        {lines.map((line, index) => (
          <div key={index} className="terminal-line" data-kind={line.kind}>
            {line.kind === "input" && <Prompt />}
            {line.text}
          </div>
        ))}
      </div>
      <form className="terminal-prompt" onSubmit={submit}>
        <Prompt />
        <input
          ref={inputRef}
          aria-label="Command"
          autoComplete="off"
          autoCapitalize="off"
          spellCheck={false}
          value={command}
          onChange={(event) => setCommand(event.currentTarget.value)}
        />
        {/* The composer’s return keycap, shown under the same rule: only with text. */}
        {command.trim() && (
          <button
            type="submit"
            className="chat-composer-action chat-composer-submit terminal-run"
            aria-label="Run, or press Enter"
            title="Run"
          >
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <path d="M20 5v7a3 3 0 0 1-3 3H5m4-4-4 4 4 4" />
            </svg>
          </button>
        )}
      </form>
    </section>
  );
}

function Prompt() {
  return (
    <span className="terminal-ps1" aria-hidden="true">
      <span>{TERMINAL_CWD}</span> <b>$</b>{" "}
    </span>
  );
}
