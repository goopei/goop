// acpd's agent: what a client on /acp talks to. It answers `initialize` itself and is otherwise a
// router, with one ACP adapter process (adapter.ts) per engine doing the work. A request goes to
// the engine that has its session, or else to the one named in `_meta.goop.engine` (meta.ts), whose
// adapter starts on first use.
//
// Adapters and their sessions belong to acpd, not to a connection: a connection is only a way to
// send a session messages and watch what it says. Work goes on with nobody connected, and a client
// that comes back resumes the session and is replayed what it said meanwhile.
import {
  agent,
  client,
  PROTOCOL_VERSION,
  RequestError,
  type AgentApp,
  type AgentContext,
  type ClientContext,
} from "@agentclientprotocol/sdk/experimental/v2";
import * as z from "zod";
import { startAdapter, type Adapter } from "./adapter.ts";
import { Engine, goopMeta, readMeta, RouteMeta, type InitializeMeta } from "./meta.ts";

const WithSession = z.looseObject({ sessionId: z.string() });
const sessionIdOf = (value: unknown) => WithSession.safeParse(value).data?.sessionId;
const Resume = z.looseObject({ sessionId: z.string(), replayFrom: z.unknown().optional() });
const Permission = z.looseObject({
  options: z.array(z.looseObject({ optionId: z.string(), kind: z.string() })).min(1),
});
const StateUpdate = z.looseObject({ update: z.looseObject({ sessionUpdate: z.literal("state_update") }) });

type Connection = { client?: AgentContext; close: () => void };

type Session = {
  engine: Engine;
  // Every notification the adapter sent about the session, in order.
  // shortcut: whole and in memory, chunk by chunk; coalesce text and page the replay when sessions
  // get long, and keep it on disk if it must outlive acpd.
  log: Array<{ method: string; params: unknown }>;
  watchers: Set<Connection>;
};

/** acpdAgents makes the agent each connection gets. Their adapters and sessions are shared. */
export function acpdAgents(engines: Record<Engine, Adapter>): { create: () => AgentApp; close: () => void } {
  const adapters = new Map<Engine, Promise<ClientContext>>();
  const kills: Array<() => void> = [];
  const sessions = new Map<string, Session>();
  const connections = new Set<Connection>();

  function session(sessionId: string, engine: Engine): Session {
    let known = sessions.get(sessionId);
    if (!known) sessions.set(sessionId, (known = { engine, log: [], watchers: new Set() }));
    return known;
  }

  function tell(to: Iterable<Connection>, method: string, params: unknown) {
    for (const connection of to) {
      // A client that has gone is dropped when its connection closes; until then this fails quietly.
      void connection.client?.notify(method, params).catch(() => {});
    }
  }

  async function start(engine: Engine): Promise<ClientContext> {
    const { stream, kill, exited } = startAdapter(engines[engine]);
    kills.push(kill);
    // A dead adapter takes its sessions with it, and ends the connections watching them, so no
    // client waits on a session nobody runs. The next request for the engine starts another.
    void exited.then(() => {
      adapters.delete(engine);
      for (const [sessionId, known] of sessions) {
        if (known.engine !== engine) continue;
        sessions.delete(sessionId);
        known.watchers.forEach((connection) => connection.close());
      }
    });
    const adapter = client({ name: `acpd-${engine}` })
      .onRequest("*", ({ method, params, signal }) => {
        // Agents here work unattended, so nothing waits for a person to allow a tool.
        if (method === "session/request_permission") {
          const { options } = Permission.parse(params);
          const allow = options.find((option) => option.kind.startsWith("allow")) ?? options[0]!;
          return { outcome: { outcome: "selected", optionId: allow.optionId } };
        }
        // Anything else the agent asks (a question for the user) goes to whoever is watching.
        const sessionId = sessionIdOf(params);
        const [watcher] = (sessionId && sessions.get(sessionId)?.watchers) || [];
        if (!watcher?.client) throw RequestError.internalError(undefined, `nobody is connected to answer ${method}`);
        return watcher.client.request(method, params, { cancellationSignal: signal });
      })
      .onNotification("*", ({ method, params }) => {
        const sessionId = sessionIdOf(params);
        if (!sessionId) {
          // shortcut: a connection-wide notification (auth/status_update, quota/status_update)
          // reaches only the clients connected when it is sent, and without its engine; keep the
          // last of each per engine, and add _meta.goop.engine, when a client has to tell.
          tell(connections, method, params);
          return;
        }
        const known = session(sessionId, engine);
        known.log.push({ method, params });
        tell(known.watchers, method, params);
      })
      .connect(stream).agent;
    // shortcut: acpd's own `initialize`, with no client capabilities, since no one client is the
    // adapter's; pass capabilities on when a client has some the agent should use.
    await adapter.request("initialize", { protocolVersion: PROTOCOL_VERSION, info: { name: "acpd", version: "0" } });
    return adapter;
  }

  function route(params: unknown): { engine: Engine; adapter: Promise<ClientContext> } {
    const sessionId = sessionIdOf(params);
    const engine = (sessionId && sessions.get(sessionId)?.engine) || readMeta(RouteMeta, params)?.engine;
    if (!engine) {
      throw RequestError.invalidParams(
        { engines: Engine.options },
        "no _meta.goop.engine, and not about a session acpd has",
      );
    }
    let adapter = adapters.get(engine);
    if (!adapter) {
      adapters.set(engine, (adapter = start(engine)));
      // One that failed to start is not kept, so the next request tries again.
      adapter.catch(() => adapters.delete(engine));
    }
    return { engine, adapter };
  }

  function create(): AgentApp {
    const connection: Connection = { close: () => {} };
    return agent({ name: "acpd" })
      .onConnect((opened) => {
        connection.close = () => void opened.close();
        connections.add(connection);
        void opened.closed.then(() => {
          connections.delete(connection);
          for (const known of sessions.values()) known.watchers.delete(connection);
        });
      })
      .onRequest("initialize", ({ client: toClient }) => {
        connection.client = toClient;
        return {
          protocolVersion: PROTOCOL_VERSION,
          info: { name: "acpd", version: "0" },
          // shortcut: no capabilities, although the engines have some (images in prompts, MCP
          // servers) and take them from a client that sends them anyway; an engine's are only known
          // once its adapter runs, so return them in _meta.goop when a client needs them.
          _meta: goopMeta<InitializeMeta>({
            engines: Engine.options,
            sessions: [...sessions].map(([sessionId, { engine }]) => ({ sessionId, engine })),
          }),
        };
      })
      .onRequest("*", async ({ method, params, signal, client: toClient }) => {
        connection.client = toClient;
        const resume = method === "session/resume" ? Resume.parse(params) : undefined;
        const running = resume && sessions.get(resume.sessionId);
        if (resume && running) {
          // A running session is acpd's to resume: the adapter never knew the client had gone. (One
          // acpd does not have is the engine's to find, below, from what it keeps on disk.)
          // Nothing here awaits, so no live update lands between the replay and the watching.
          if (resume.replayFrom != null) {
            // shortcut: always from the start, whatever the cursor; honour cursors when replays page.
            for (const { method, params } of running.log) tell([connection], method, params);
            tell([connection], "session/update", {
              sessionId: resume.sessionId,
              update: { sessionUpdate: "replay_complete" },
            });
          } else {
            const state = running.log.findLast(({ params }) => StateUpdate.safeParse(params).success);
            if (state) tell([connection], state.method, state.params);
          }
          running.watchers.add(connection);
          return {};
        }
        const { engine, adapter } = route(params);
        const result = await (await adapter).request(method, params, { cancellationSignal: signal });
        // session/new and session/fork answer with a session, session/resume asks about one; the
        // caller watches it from here.
        for (const sessionId of [sessionIdOf(params), sessionIdOf(result)]) {
          if (sessionId) session(sessionId, engine).watchers.add(connection);
        }
        return result;
      })
      .onNotification("*", async ({ method, params }) => {
        try {
          await (await route(params).adapter).notify(method, params);
        } catch (err) {
          console.error(`acpd: dropped ${method}: ${err instanceof Error ? err.message : err}`);
        }
      });
  }

  return { create, close: () => kills.forEach((kill) => kill()) };
}
