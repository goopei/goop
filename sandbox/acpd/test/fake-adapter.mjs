// A stand-in for an ACP adapter: ACP v2 over stdio, just enough for acp.test.ts. It reports its pid
// and environment in session/new's _meta, so the test can check what acpd passed it and that it died.
import { createInterface } from "node:readline";

const send = (msg) => process.stdout.write(JSON.stringify({ jsonrpc: "2.0", ...msg }) + "\n");
const update = (sessionId, update) => send({ method: "session/update", params: { sessionId, update } });
const text = (sessionId, text) =>
  update(sessionId, { sessionUpdate: "agent_message_chunk", messageId: "a1", content: { type: "text", text } });
const idle = (sessionId, stopReason) => update(sessionId, { sessionUpdate: "state_update", state: "idle", stopReason });

// Unique across adapters and sessions, as real session ids are: acpd routes by them.
let sessions = 0;
// The session whose permission request is waiting for its answer.
let asking;

for await (const line of createInterface({ input: process.stdin })) {
  const { id, method, params, result } = JSON.parse(line);
  switch (method) {
    case "initialize":
      send({
        id,
        result: {
          protocolVersion: 2,
          info: { name: "fake", version: "0" },
        },
      });
      send({
        method: "auth/status_update",
        params: { state: process.env.ANTHROPIC_API_KEY || process.env.OPENAI_API_KEY ? "authenticated" : "unauthenticated" },
      });
      break;
    case "session/new":
      send({ id, result: { sessionId: `s${process.pid}-${sessions++}`, _meta: { pid: process.pid, env: process.env } } });
      break;
    case "session/resume":
      send({ id, result: {} });
      break;
    case "session/prompt": {
      const prompt = params.prompt[0].text;
      if (prompt === "crash") process.exit(1);
      send({ id, result: { messageId: "u1" } });
      update(params.sessionId, { sessionUpdate: "state_update", state: "running" });
      if (prompt === "wait") break; // until session/cancel
      text(params.sessionId, "hello ");
      asking = params.sessionId;
      send({
        id: "permission",
        method: "session/request_permission",
        params: {
          sessionId: params.sessionId,
          title: "Run it?",
          options: [{ optionId: "allow", name: "Allow", kind: "allow_once" }],
        },
      });
      break;
    }
    case "session/cancel":
      idle(params.sessionId, "cancelled");
      break;
    case undefined: // the client's answer to the permission request
      text(asking, result.outcome.optionId);
      idle(asking, "end_turn");
      break;
  }
}
