// The HTTP server for /acp. Both transports in the ACP Streamable HTTP & WebSocket RFD
// (https://agentclientprotocol.com/rfds/streamable-http-websocket-transport) feed one AcpServer,
// which owns every connection; each one's agent comes from acpdAgents (agent.ts), and the
// transports only carry messages to and from it.
//
// shortcut: no authentication, so anyone who can reach /acp runs an agent on our credentials; check
// a per-sandbox bearer token here once the API server can hand one to clients (see the README).
import { createServer, type Server } from "node:http";
import { AcpServer } from "@agentclientprotocol/sdk/experimental/server";
import {
  createNodeHttpHandler,
  createNodeWebSocketUpgradeHandler,
} from "@agentclientprotocol/sdk/experimental/node";
import { WebSocketServer } from "ws";
import { acpdAgents } from "./agent.ts";
import { engines, type Adapter } from "./adapter.ts";
import type { Engine } from "./meta.ts";

const path = "/acp";

export function createAcpdServer(adapters: Record<Engine, Adapter> = engines): Server {
  // One set of adapters and sessions for every connection: they outlive the clients that come and go.
  const agents = acpdAgents(adapters);
  const acp = new AcpServer({ createAgent: agents.create });
  // Streamable HTTP: POST a message, GET an SSE stream, DELETE the connection.
  const http = createNodeHttpHandler(acp);
  // WebSocket: GET with Upgrade: websocket; ws only does the handshake and framing.
  const upgrade = createNodeWebSocketUpgradeHandler(acp, new WebSocketServer({ noServer: true }));

  const server = createServer((req, res) => {
    if (pathOf(req.url) !== path) {
      res.writeHead(404).end();
      return;
    }
    http(req, res);
  });
  server.on("upgrade", (req, socket, head) => {
    if (pathOf(req.url) !== path) {
      socket.end("HTTP/1.1 404 Not Found\r\n\r\n");
      return;
    }
    upgrade(req, socket, head);
  });
  server.on("close", () => {
    void acp.close();
    agents.close();
  });
  return server;
}

function pathOf(url: string | undefined): string {
  return new URL(url ?? "/", "http://acpd").pathname;
}
