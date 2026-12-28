import assert from "node:assert/strict";
import test from "node:test";
import type { SessionUpdate } from "@agentclientprotocol/sdk/experimental/v2";
import { addUserMessage, applyUpdate, awaitingReply, EMPTY, summarizeTools, toTurns } from "../src/features/acp/timeline.ts";

const fold = (...updates: object[]) =>
  updates.reduce((timeline, update) => applyUpdate(timeline, update as SessionUpdate), EMPTY);
const chunk = (sessionUpdate: string, messageId: string, text: string) => ({
  sessionUpdate,
  messageId,
  content: { type: "text", text },
});

test("chunks of one message join, and a new message id starts another", () => {
  const { items } = fold(
    chunk("agent_message_chunk", "a", "Hel"),
    chunk("agent_thought_chunk", "a", "hmm"),
    chunk("agent_message_chunk", "a", "lo"),
    chunk("agent_message_chunk", "b", "Bye"),
  );
  assert.deepEqual(items, [
    { kind: "agent", id: "a", text: "Hello" },
    { kind: "thought", id: "a", text: "hmm" },
    { kind: "agent", id: "b", text: "Bye" },
  ]);
});

test("a whole message replaces its chunks, and content that is not text is named", () => {
  const { items } = fold(chunk("agent_message_chunk", "a", "Hel"), {
    sessionUpdate: "agent_message",
    messageId: "a",
    content: [{ type: "text", text: "Hello " }, { type: "image" }],
  });
  assert.deepEqual(items, [{ kind: "agent", id: "a", text: "Hello [image]" }]);
});

test("a tool call keeps the fields an update leaves out", () => {
  const { items } = fold(
    { sessionUpdate: "tool_call_update", toolCallId: "t", title: "Read a.ts", status: "in_progress" },
    { sessionUpdate: "tool_call_update", toolCallId: "t", title: null, status: "completed" },
  );
  assert.deepEqual(items, [{ kind: "tool", id: "t", title: "Read a.ts", status: "completed" }]);
});

test("state follows state_update, with why it went idle", () => {
  const running = fold({ sessionUpdate: "state_update", state: "running" });
  assert.equal(running.state, "running");
  const idle = applyUpdate(running, { sessionUpdate: "state_update", state: "idle", stopReason: "end_turn" });
  assert.deepEqual([idle.state, idle.stopReason], ["idle", "end_turn"]);
});

test("an update that is not shown returns the same timeline", () => {
  const before = fold(chunk("agent_message_chunk", "a", "Hi"));
  assert.equal(applyUpdate(before, { sessionUpdate: "_goop_whatever" }), before);
  assert.equal(applyUpdate(before, { sessionUpdate: "usage_update" } as SessionUpdate), before);
});

test("a sent prompt goes where it was sent, and is not doubled by the agent's echo", () => {
  const replied = fold(chunk("agent_message_chunk", "a", "Hi"), chunk("agent_message_chunk", "b", "there"));
  assert.deepEqual(
    addUserMessage(replied, "u", "hey", 1).items.map((item) => item.id),
    ["a", "u", "b"],
  );
  const echoed = applyUpdate(replied, chunk("user_message_chunk", "u", "hey") as SessionUpdate);
  assert.equal(addUserMessage(echoed, "u", "hey", 0), echoed);
});

test("a chat awaits its reply until the agent says something, unless it failed or stopped", () => {
  const prompted = addUserMessage(EMPTY, "u", "Hi", 0);
  assert.equal(awaitingReply(EMPTY, "connecting", ""), true);
  assert.equal(awaitingReply(EMPTY, "ready", "", "Hi"), true);
  assert.equal(awaitingReply(EMPTY, "ready", ""), false);
  assert.equal(awaitingReply(prompted, "ready", "", "Hi"), false);
  assert.equal(awaitingReply({ ...prompted, state: "running" }, "ready", "", "Hi"), true);
  const answered = applyUpdate({ ...prompted, state: "running" }, chunk("agent_message_chunk", "a", "Yo") as SessionUpdate);
  assert.equal(awaitingReply(answered, "ready", "", "Hi"), false);
  assert.equal(awaitingReply(EMPTY, "connecting", "boom"), false);
  assert.equal(awaitingReply(EMPTY, "closed", ""), false);
});

const tool = (id: string, status: string, toolKind?: string) =>
  ({ kind: "tool", id, title: id, status, ...(toolKind && { toolKind }) }) as const;

test("a tool call keeps the kind an update leaves out", () => {
  const { items } = fold(
    { sessionUpdate: "tool_call_update", toolCallId: "t", title: "ls", kind: "execute" },
    { sessionUpdate: "tool_call_update", toolCallId: "t", status: "completed" },
  );
  assert.deepEqual(items, [{ kind: "tool", id: "t", title: "ls", status: "completed", toolKind: "execute" }]);
});

test("a chat splits into exchanges, each answered by the agent's last message", () => {
  const user = (id: string) => ({ kind: "user", id, text: id }) as const;
  const agent = (id: string) => ({ kind: "agent", id, text: id }) as const;
  const thought = { kind: "thought", id: "h", text: "hmm" } as const;
  assert.deepEqual(toTurns([thought, user("q1"), tool("1", "completed"), agent("note"), tool("2", "in_progress"), agent("a1"), user("q2")]), [
    { id: "h", question: "", work: [thought], answer: "" },
    { id: "q1", question: "q1", work: [tool("1", "completed"), agent("note"), tool("2", "in_progress")], answer: "a1" },
    { id: "q2", question: "q2", work: [], answer: "" },
  ]);
});

test("a run of tool calls is summed up by what they did", () => {
  assert.equal(
    summarizeTools([
      tool("1", "completed", "read"),
      tool("2", "completed", "execute"),
      tool("3", "completed", "read"),
      tool("4", "completed"),
    ]),
    "Read 2 files · ran 1 command · took 1 other step",
  );
});

test("with a clock, a tool call keeps when it was first heard of and when it ended", () => {
  const update = (status: string) => ({ sessionUpdate: "tool_call_update", toolCallId: "t", title: "ls", status }) as SessionUpdate;
  let timeline = applyUpdate(EMPTY, update("in_progress"), 1000);
  timeline = applyUpdate(timeline, update("in_progress"), 1200);
  timeline = applyUpdate(timeline, update("completed"), 1500);
  timeline = applyUpdate(timeline, update("completed"), 1900);
  assert.deepEqual(timeline.items, [
    { kind: "tool", id: "t", title: "ls", status: "completed", started: 1000, ended: 1500 },
  ]);
});
