import { test } from "node:test";
import assert from "node:assert/strict";
import type { AddressInfo } from "node:net";
import { setTimeout as sleep } from "node:timers/promises";
import { client, PROTOCOL_VERSION, type ClientContext } from "@agentclientprotocol/sdk/experimental/v2";
import { createHttpStream } from "@agentclientprotocol/sdk/experimental/http-client";
import { createWebSocketStream } from "@agentclientprotocol/sdk/experimental/ws-client";
import { createAcpdServer } from "../src/server.ts";
import { engines } from "../src/adapter.ts";
import { goopMeta, InitializeMeta, readMeta, type Engine, type RouteMeta } from "../src/meta.ts";

const initialize = { protocolVersion: PROTOCOL_VERSION, info: { name: "test", version: "0" } };
const invalidParams = { code: -32602 };

function alive(pid: number): boolean {
  try {
    process.kill(pid, 0);
    return true;
  } catch {
    return false;
  }
}

/** start makes a session on an engine, and returns it with what its fake adapter said of itself. */
async function start(agent: ClientContext, engine: Engine) {
  const session = await agent.buildSession({ cwd: "/tmp", _meta: goopMeta<RouteMeta>({ engine }) }).start();
  const adapter = session.newSessionResponse._meta as { pid: number; env: Record<string, string> };
  return { session, adapter };
}

type Update = { sessionId: string; update: { sessionUpdate: string; content?: { text?: string } } };

/** texts joins the agent's words in a session's updates. */
const texts = (updates: Update[], sessionId: string) =>
  updates
    .filter((u) => u.sessionId === sessionId && u.update.sessionUpdate === "agent_message_chunk")
    .map((u) => u.update.content?.text)
    .join("");

test("/acp routes each session to its engine's adapter, over Streamable HTTP and WebSocket", async (t) => {
  // The real engines' settings with a fake adapter, so the test covers the environment allowlist.
  process.env.ANTHROPIC_API_KEY = "test-key";
  process.env.OPENAI_API_KEY = "codex-key";
  const script = new URL("fake-adapter.mjs", import.meta.url).pathname;
  const server = createAcpdServer({
    claude: { ...engines.claude, script },
    codex: { ...engines.codex, script },
  });
  await new Promise<void>((resolve) => server.listen(0, "127.0.0.1", resolve));
  let closed = false;
  const close = () => (closed ? undefined : ((closed = true), new Promise((resolve) => server.close(resolve))));
  t.after(close);
  const { port } = server.address() as AddressInfo;
  const everyPid = new Set<number>();

  for (const [name, stream] of [
    ["http", () => createHttpStream(`http://127.0.0.1:${port}/acp`)],
    ["websocket", () => createWebSocketStream(`ws://127.0.0.1:${port}/acp`)],
  ] as const) {
    await t.test(name, async () => {
      const left = await client({ name: "test" }).connectWith(stream(), async (agent) => {
        const res = await agent.request("initialize", initialize);
        assert.equal(res.info.name, "acpd");
        assert.deepEqual(readMeta(InitializeMeta, res)?.engines, ["claude", "codex"]);

        // The engine is required, and one acpd knows.
        await assert.rejects(agent.buildSession("/tmp").start(), invalidParams);
        await assert.rejects(
          agent.buildSession({ cwd: "/tmp", _meta: { goop: { engine: "gemini" } } }).start(),
          invalidParams,
        );

        const { session, adapter: claude } = await start(agent, "claude");
        await session.prompt("hi");
        // Streamed text on either side of a permission request, which acpd allowed itself: this
        // client has no handler for it.
        assert.equal(await session.readTextUntilIdle(), "hello allow");

        await session.prompt("wait");
        await agent.notify("session/cancel", { sessionId: session.sessionId });
        for (;;) {
          const msg = await session.nextUpdate();
          if (msg.kind !== "stop") continue;
          assert.equal(msg.stopReason, "cancelled");
          break;
        }

        assert.equal(claude.env.ANTHROPIC_API_KEY, "test-key");
        assert.equal(claude.env.CLAUDE_AGENT_ACP_PROTOCOL, "v2");
        assert.equal(claude.env.PATH, process.env.PATH);
        assert.ok(!("OPENAI_API_KEY" in claude.env), "only the adapter's own credentials are passed");

        // Another engine is another adapter, and each session's prompts go to its own.
        const { session: other, adapter: codex } = await start(agent, "codex");
        assert.notEqual(codex.pid, claude.pid);
        assert.equal(codex.env.OPENAI_API_KEY, "codex-key");
        assert.ok(!("ANTHROPIC_API_KEY" in codex.env));
        await other.prompt("hi");
        assert.equal(await other.readTextUntilIdle(), "hello allow");
        // A second session on an engine shares its adapter.
        assert.equal((await start(agent, "claude")).adapter.pid, claude.pid);

        // A prompt whose answer this connection does not stay for.
        const { session: unwatched } = await start(agent, "claude");
        await unwatched.prompt("hi");
        return { pids: [claude.pid, codex.pid], watched: session.sessionId, unwatched: unwatched.sessionId };
      });
      left.pids.forEach((pid) => everyPid.add(pid));

      // The connection is gone; the adapters and their sessions are not.
      await sleep(200);
      assert.ok(left.pids.every(alive), "an adapter died with its connection");

      const updates: Update[] = [];
      const app = client({ name: "test" }).onNotification("session/update", ({ params }) => void updates.push(params as Update));
      await app.connectWith(stream(), async (agent) => {
        const res = await agent.request("initialize", initialize);
        const running = readMeta(InitializeMeta, res)!.sessions;
        assert.deepEqual(running.find((s) => s.sessionId === left.unwatched), { sessionId: left.unwatched, engine: "claude" });

        // Resuming with a replay tells this client everything the session said, then that it is done.
        await agent.request("session/resume", { sessionId: left.unwatched, cwd: "/tmp", replayFrom: { type: "start" } });
        assert.equal(texts(updates, left.unwatched), "hello allow", "the work went on with nobody connected");
        assert.equal(updates.at(-1)?.update.sessionUpdate, "replay_complete");

        // Without a replay it is told only where the session stands.
        updates.length = 0;
        await agent.request("session/resume", { sessionId: left.watched, cwd: "/tmp" });
        assert.deepEqual(updates.map((u) => u.update.sessionUpdate), ["state_update"]);

        // And it now watches the session: a new prompt's answer reaches it, from the same adapter.
        updates.length = 0;
        await agent.request("session/prompt", { sessionId: left.watched, prompt: [{ type: "text", text: "hi" }] });
        for (let i = 0; texts(updates, left.watched) !== "hello allow"; i++) {
          assert.ok(i < 50, "the resumed session's updates did not arrive");
          await sleep(20);
        }
      });
    });

    await t.test(`${name}: a session acpd does not have is resumed on the engine named`, async () => {
      await client({ name: "test" }).connectWith(stream(), async (agent) => {
        await agent.request("initialize", initialize);
        const resume = { sessionId: `elsewhere-${name}`, cwd: "/tmp" };
        await assert.rejects(agent.request("session/resume", resume), invalidParams);
        await agent.request("session/resume", { ...resume, _meta: goopMeta<RouteMeta>({ engine: "codex" }) });
        // From here the session routes by its id alone.
        await agent.request("session/resume", resume);
      });
    });

    await t.test(`${name}: an adapter that exits fails the connections watching its sessions`, async () => {
      let crashed = 0;
      await assert.rejects(
        client({ name: "test" }).connectWith(stream(), async (agent) => {
          await agent.request("initialize", initialize);
          const { session, adapter } = await start(agent, "claude");
          crashed = adapter.pid;
          await session.prompt("crash");
        }),
      );
      // Its sessions went with it, and the next request for the engine starts another.
      await client({ name: "test" }).connectWith(stream(), async (agent) => {
        const res = await agent.request("initialize", initialize);
        assert.ok(readMeta(InitializeMeta, res)!.sessions.every((s) => s.engine !== "claude"));
        const { adapter } = await start(agent, "claude");
        assert.notEqual(adapter.pid, crashed);
        everyPid.add(adapter.pid);
      });
    });
  }

  const other = await fetch(`http://127.0.0.1:${port}/other`);
  assert.equal(other.status, 404);

  // Stopping acpd stops its adapters.
  await close();
  for (let i = 0; [...everyPid].some(alive); i++) {
    assert.ok(i < 50, "an adapter outlived acpd");
    await sleep(100);
  }
});
