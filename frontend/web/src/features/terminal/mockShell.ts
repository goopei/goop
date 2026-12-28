export type TerminalLine = { kind: "input" | "output" | "muted"; text: string };

export const TERMINAL_HOST = "goop-dev";
export const TERMINAL_CWD = "~/goop";

export const welcomeLines: TerminalLine[] = [
  { kind: "muted", text: `Connected to ${TERMINAL_HOST} in 1.2s. Last session 2h ago.` },
];

// shortcut: canned replies with no sandbox behind them, replace with sandboxd's shell stream.
const replies: Record<string, TerminalLine[]> = {
  help: [{ kind: "muted", text: "Try ls, git status, goop apps, clear or exit." }],
  ls: [{ kind: "output", text: "acp-adapters  acpd  api-server  database  e2b  frontend  README.md" }],
  pwd: [{ kind: "output", text: "/home/user/goop" }],
  "git status": [
    { kind: "output", text: "On branch main" },
    { kind: "output", text: " M frontend/web/src/app/App.tsx" },
    { kind: "output", text: " M frontend/web/src/styles/theme.css" },
    { kind: "output", text: "?? acpd/" },
    { kind: "output", text: "?? api-server/" },
  ],
  "goop apps": [
    { kind: "muted", text: "APP            STATE        SANDBOX" },
    { kind: "output", text: "pr-review      needs you    sbx-7f2a" },
    { kind: "output", text: "expenses       needs you    sbx-19c4" },
    { kind: "output", text: "email-digest   done         sbx-a03e" },
    { kind: "output", text: "coding         running      sbx-5d81" },
  ],
};

export type ShellResult = { lines: TerminalLine[]; clear?: boolean; exit?: boolean };

export function runCommand(input: string): ShellResult {
  const command = input.trim().replace(/\s+/g, " ");
  if (command === "") return { lines: [] };
  if (command === "clear") return { lines: [], clear: true };
  if (command === "exit") return { lines: [], exit: true };
  return {
    lines: replies[command] ?? [
      { kind: "output", text: `${command.split(" ")[0]}: command not found` },
    ],
  };
}
