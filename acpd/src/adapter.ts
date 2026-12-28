// The ACP adapters acpd runs, one process per engine in use (agent.ts routes to them).
import { spawn } from "node:child_process";
import { dirname, resolve } from "node:path";
import { Readable, Writable } from "node:stream";
import { ndJsonStream, type Stream } from "@agentclientprotocol/sdk/experimental/v2";
import type { Engine } from "./meta.ts";

export type Adapter = {
  /** The adapter's script, run on acpd's own Node (process.execPath). It speaks ACP over stdio. */
  script: string;
  /** Variables set for the adapter. */
  env: Record<string, string>;
  /** The credential variables passed on from acpd's environment: secrets, so never flags. */
  credentials: string[];
};

// acpd runs on /opt/goop/acp/<libc>/bin/node (see the README's Adapters section).
const baked = (pkg: string) =>
  resolve(dirname(process.execPath), "../../node_modules/@agentclientprotocol", pkg, "dist/index.js");

// The adapter for each engine a request can name in _meta.goop.engine (meta.ts).
export const engines: Record<Engine, Adapter> = {
  claude: {
    script: baked("claude-agent-acp"),
    // v2 only, as acpd's clients are: a client asking for v1 is refused instead of quietly served v1.
    env: { CLAUDE_AGENT_ACP_PROTOCOL: "v2" },
    credentials: [
      "ANTHROPIC_API_KEY",
      "CLAUDE_CODE_OAUTH_TOKEN",
      // Claude on Amazon Bedrock: the switch, the AWS key and region, and the models to ask for,
      // which Bedrock names its own way (an inference profile id).
      "CLAUDE_CODE_USE_BEDROCK",
      "AWS_ACCESS_KEY_ID",
      "AWS_SECRET_ACCESS_KEY",
      "AWS_REGION",
      "ANTHROPIC_MODEL",
      "ANTHROPIC_DEFAULT_HAIKU_MODEL",
      "ANTHROPIC_SMALL_FAST_MODEL",
    ],
  },
  // codex-acp takes the protocol version from `initialize`, so it has nothing to set.
  codex: { script: baked("codex-acp"), env: {}, credentials: ["CODEX_API_KEY", "OPENAI_API_KEY"] },
};

// What the adapter, and the commands its agent runs, get of acpd's environment besides credentials.
// An allowlist, so nothing else the worker gives sandboxd reaches the agent.
const passed = ["HOME", "PATH", "USER", "LOGNAME", "SHELL", "LANG", "LC_ALL", "TERM", "TMPDIR"];

/** startAdapter runs an adapter process. Whoever starts it kills it. */
export function startAdapter(adapter: Adapter): { stream: Stream; kill: () => void; exited: Promise<void> } {
  const env: Record<string, string> = {};
  for (const name of [...passed, ...adapter.credentials]) {
    const value = process.env[name];
    if (value !== undefined) env[name] = value;
  }
  // stderr is inherited, so the adapter's logs land in acpd's.
  const child = spawn(process.execPath, [adapter.script], {
    env: { ...env, ...adapter.env },
    stdio: ["pipe", "pipe", "inherit"],
  });
  const exited = new Promise<void>((done) => {
    child.once("exit", (code, signal) => {
      console.error(`acpd: adapter exited (${signal ?? code})`);
      done();
    });
    child.once("error", (err) => {
      console.error(`acpd: adapter failed to start: ${err.message}`);
      done();
    });
  });
  return {
    stream: ndJsonStream(Writable.toWeb(child.stdin), Readable.toWeb(child.stdout) as ReadableStream<Uint8Array>),
    // shortcut: SIGTERM only, which the adapters handle by stopping their agent; kill the process
    // group, then SIGKILL, if adapters are ever seen to outlive it.
    kill: () => void child.kill(),
    exited,
  };
}
