// What a chat shows of an ACP v2 session: its `session/update` notifications folded into a list.
import type {
  ContentBlock,
  SessionUpdate,
} from "@agentclientprotocol/sdk/experimental/v2";

export type Item =
  | { kind: "user" | "agent" | "thought"; id: string; text: string }
  // toolKind is ACP's ToolKind (read, edit, execute, …), when the agent says it. started and ended
  // are when this client heard of the call and of its end (ms), as ACP carries no timings.
  | {
      kind: "tool";
      id: string;
      title: string;
      status: string;
      toolKind?: string;
      started?: number;
      ended?: number;
    };

export type Timeline = {
  items: Item[];
  state: string; // running | idle | requires_action, or whatever a later agent sends
  stopReason?: string; // why it last went idle
};

export const EMPTY: Timeline = { items: [], state: "idle" };

type Message = Extract<Item, { text: string }>;
export type Tool = Extract<Item, { kind: "tool" }>;

const str = (value: unknown) => (typeof value === "string" ? value : "");
// What the agent sends is read field by field, since the protocol is a preview and still changing.
const fields = (value: unknown) =>
  (value && typeof value === "object" ? value : {}) as Record<string, unknown>;

// shortcut: only text is shown; render images and resource links when agents send them.
const blockText = (block: unknown) => {
  const { type, text } = fields(block) as Partial<ContentBlock> & { text?: unknown };
  return type === "text" ? str(text) : `[${str(type) || "content"}]`;
};

function upsert<I extends Item>(
  timeline: Timeline,
  kind: I["kind"],
  id: string,
  change: (before: I | undefined) => I,
): Timeline {
  const at = timeline.items.findIndex((item) => item.kind === kind && item.id === id);
  const items =
    at < 0
      ? [...timeline.items, change(undefined)]
      : timeline.items.map((item, index) => (index === at ? change(item as I) : item));
  return { ...timeline, items };
}

const CHUNKS: Record<string, Message["kind"]> = {
  user_message_chunk: "user",
  agent_message_chunk: "agent",
  agent_thought_chunk: "thought",
};
const MESSAGES: Record<string, Message["kind"]> = {
  user_message: "user",
  agent_message: "agent",
  agent_thought: "thought",
};

/**
 * applyUpdate folds one session update in. Updates it does not show return the same timeline.
 * `now`, when given, times tool calls.
 */
export function applyUpdate(timeline: Timeline, update: SessionUpdate, now?: number): Timeline {
  const u = fields(update);
  const type = str(u.sessionUpdate);
  if (Object.hasOwn(CHUNKS, type)) {
    const kind = CHUNKS[type]!;
    const id = str(u.messageId);
    return upsert<Message>(timeline, kind, id, (before) => ({
      kind,
      id,
      text: (before?.text ?? "") + blockText(u.content),
    }));
  }
  if (Object.hasOwn(MESSAGES, type)) {
    // The whole message, replacing whatever chunks of it came before. No content: nothing new.
    if (!Array.isArray(u.content)) return timeline;
    const kind = MESSAGES[type]!;
    const id = str(u.messageId);
    const text = u.content.map(blockText).join("");
    return upsert<Message>(timeline, kind, id, () => ({ kind, id, text }));
  }
  if (type === "tool_call_update") {
    const id = str(u.toolCallId);
    // A field left out or null is unchanged.
    return upsert<Tool>(timeline, "tool", id, (before) => {
      const status = str(u.status) || before?.status || "pending";
      const toolKind = str(u.kind) || before?.toolKind;
      const tool: Tool = {
        kind: "tool",
        id,
        title: str(u.title) || before?.title || str(u.name) || "Tool",
        status,
        ...(toolKind && { toolKind }),
      };
      if (now === undefined) return tool;
      const ended = before?.ended ?? (status === "pending" || status === "in_progress" ? undefined : now);
      return { ...tool, started: before?.started ?? now, ...(ended !== undefined && { ended }) };
    });
  }
  if (type === "state_update") {
    return { ...timeline, state: str(u.state), stopReason: str(u.stopReason) || undefined };
  }
  return timeline;
}

/**
 * addUserMessage puts a prompt this client sent at `index`, unless the agent already reported it
 * (some echo it as `user_message`, and a replay has it).
 */
export function addUserMessage(timeline: Timeline, id: string, text: string, index: number): Timeline {
  if (timeline.items.some((item) => item.kind === "user" && item.id === id)) return timeline;
  const items = [...timeline.items];
  items.splice(index, 0, { kind: "user", id, text });
  return { ...timeline, items };
}

/**
 * awaitingReply says whether a chat is still waiting on the agent's first output: connecting, the
 * first prompt not yet taken, or the agent running without having said anything.
 */
export function awaitingReply(
  timeline: Timeline,
  status: "connecting" | "ready" | "closed",
  error: string,
  firstPrompt?: string,
): boolean {
  if (error || status === "closed") return false;
  if (timeline.items.some((item) => item.kind !== "user")) return false;
  const prompted = timeline.items.some((item) => item.kind === "user");
  return status === "connecting" || timeline.state === "running" || (Boolean(firstPrompt) && !prompted);
}

/**
 * An exchange: a prompt (empty when items come before any) and what followed it. The answer is the
 * agent's last message; its earlier messages were notes along the way, so they stay in `work`.
 */
export type Turn = { id: string; question: string; work: Item[]; answer: string };

/** toTurns splits a chat into exchanges, one per prompt. */
export function toTurns(items: Item[]): Turn[] {
  const turns: Turn[] = [];
  for (const item of items) {
    if (item.kind === "user" || !turns.length)
      turns.push({ id: item.id, question: item.kind === "user" ? item.text : "", work: [], answer: "" });
    if (item.kind !== "user") turns.at(-1)!.work.push(item);
  }
  return turns.map((turn) => {
    const at = turn.work.map((item) => item.kind).lastIndexOf("agent");
    if (at < 0) return turn;
    const answer = (turn.work[at] as Message).text;
    return { ...turn, answer, work: turn.work.filter((_, index) => index !== at) };
  });
}

const DID: Record<string, [verb: string, one: string, many: string]> = {
  read: ["read", "file", "files"],
  edit: ["edited", "file", "files"],
  delete: ["deleted", "file", "files"],
  move: ["moved", "file", "files"],
  search: ["ran", "search", "searches"],
  execute: ["ran", "command", "commands"],
  fetch: ["fetched", "page", "pages"],
};
const OTHER: [string, string, string] = ["took", "other step", "other steps"];

/** summarizeTools says what a run of tool calls did, e.g. "Read 7 files · ran 3 commands". */
export function summarizeTools(items: Item[]): string {
  const counts = new Map<[string, string, string], number>();
  for (const item of items) {
    if (item.kind !== "tool") continue;
    const did = DID[item.toolKind ?? ""] ?? OTHER;
    counts.set(did, (counts.get(did) ?? 0) + 1);
  }
  const text = [...counts]
    .map(([[verb, one, many], n]) => `${verb} ${n} ${n === 1 ? one : many}`)
    .join(" · ");
  return text.charAt(0).toUpperCase() + text.slice(1);
}
