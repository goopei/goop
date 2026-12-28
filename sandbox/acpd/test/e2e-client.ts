// A manual client for a running acpd (see the README): one prompt, every permission request allowed,
// every message printed.  [E2E_ENGINE=codex] node test/e2e-client.ts http://127.0.0.1:3001/acp ["prompt"]
import { client, PROTOCOL_VERSION } from "@agentclientprotocol/sdk/experimental/v2";
import { createHttpStream } from "@agentclientprotocol/sdk/experimental/http-client";
import { createWebSocketStream } from "@agentclientprotocol/sdk/experimental/ws-client";
import { Engine, goopMeta, type RouteMeta } from "../src/meta.ts";

const [url = "http://127.0.0.1:3001/acp", prompt = "Reply with the single word: pong"] = process.argv.slice(2);
const print = (label: string, value: unknown) => console.log(label, JSON.stringify(value));

const app = client({ name: "acpd-e2e" })
  .onRequest("session/request_permission", ({ params }) => {
    print("permission", params);
    const allow = params.options.find((o) => o.kind.startsWith("allow")) ?? params.options[0]!;
    return { outcome: { outcome: "selected", optionId: allow.optionId } };
  })
  .onNotification("*", ({ method, params }) => print(method, params));

await app.connectWith(url.startsWith("ws") ? createWebSocketStream(url) : createHttpStream(url), async (agent) => {
  print("initialize", await agent.request("initialize", { protocolVersion: PROTOCOL_VERSION, info: { name: "acpd-e2e", version: "0" } }));
  const engine = Engine.parse(process.env.E2E_ENGINE ?? "claude");
  const session = await agent
    .buildSession({ cwd: process.env.E2E_CWD ?? "/tmp", _meta: goopMeta<RouteMeta>({ engine }) })
    .start();
  print("session/new", session.newSessionResponse);
  print("session/prompt", await session.prompt(prompt));
  for (;;) {
    const msg = await session.nextUpdate();
    print(msg.kind, msg.update);
    if (msg.kind === "stop") break;
  }
});
