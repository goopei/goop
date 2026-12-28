import { useEffect, useRef, useState } from "react";
import {
  client,
  PROTOCOL_VERSION,
  type ClientContext,
  type InitializeResponse,
} from "@agentclientprotocol/sdk/experimental/v2";
import { createWebSocketStream } from "@agentclientprotocol/sdk/experimental/ws-client";
import { addUserMessage, applyUpdate, EMPTY, type Timeline } from "./timeline";

export type AcpSessionOptions = {
  // An ACP v2 agent's WebSocket endpoint; until there is one the session stays "connecting".
  url?: string;
  cwd: string;
  // The session to pick up and replay; without one (and none from resolveSession) a new one starts.
  sessionId?: string;
  // Picks the session to resume from what the agent said in `initialize`, for agents that list
  // theirs there.
  resolveSession?: (initialized: InitializeResponse) => string | undefined;
  // Sent as `_meta` on session/new and session/resume: whatever the agent needs that ACP has no
  // field for.
  sessionMeta?: Record<string, unknown>;
  // Sent once a new session starts. A resumed session already has it.
  firstPrompt?: string;
};

export type AcpSession = Timeline & {
  status: "connecting" | "ready" | "closed";
  sessionId?: string;
  error: string;
  // Resolves false when the prompt was not taken, so a composer can keep the draft.
  send: (text: string) => Promise<boolean>;
  cancel: () => void;
};

const reason = (error: unknown) =>
  error instanceof Error ? error.message : "Something went wrong.";

// One ACP v2 session over one connection: resumes or starts it, follows what it says, and sends it
// prompts. The session lives in the agent, so closing the page loses nothing.
export default function useAcpSession(options: AcpSessionOptions): AcpSession {
  const { url, cwd, sessionId, firstPrompt } = options;
  const [timeline, setTimeline] = useState(EMPTY);
  const [status, setStatus] = useState<AcpSession["status"]>("connecting");
  const [openSession, setOpenSession] = useState<string>();
  const [error, setError] = useState("");
  const live = useRef<{ agent: ClientContext; sessionId: string }>(undefined);
  // The latest of what is read without reopening the connection.
  const latest = useRef({ options, timeline });
  latest.current = { options, timeline };

  async function send(text: string) {
    const at = live.current;
    if (!at) return false;
    // Where the prompt belongs, should the agent start answering before it confirms taking it.
    const index = latest.current.timeline.items.length;
    try {
      const sent = await at.agent.request("session/prompt", {
        sessionId: at.sessionId,
        prompt: [{ type: "text", text }],
      });
      if (live.current !== at) return false;
      setError("");
      setTimeline((before) => addUserMessage(before, sent.messageId, text, index));
      return true;
    } catch (failed) {
      if (live.current === at) setError(reason(failed));
      return false;
    }
  }

  useEffect(() => {
    let current = true;
    let following = sessionId;
    setTimeline(EMPTY);
    setStatus("connecting");
    setOpenSession(undefined);
    setError("");
    if (!url) return;

    const connection = client({ name: "acp-chat" })
      .onNotification("session/update", ({ params }) => {
        // Until the session has an id, the one this connection is starting is the only one there is.
        if (current && (!following || params.sessionId === following)) {
          setTimeline((before) => applyUpdate(before, params.update, Date.now()));
        }
      })
      .connect(createWebSocketStream(url));
    // Requests the agent makes of this client (its questions) get the SDK's "method not found".

    const closed = () => {
      if (!current) return;
      live.current = undefined;
      setStatus("closed");
      // shortcut: no reconnect; reloading resumes the session. Reconnect with backoff once tabs
      // stay open for hours.
      setError((before) => before || "The connection to the agent closed. Reload to pick it up.");
    };
    connection.closed.then(closed, closed);

    async function open() {
      const { agent } = connection;
      const { resolveSession, sessionMeta } = latest.current.options;
      const hello = await agent.request("initialize", {
        protocolVersion: PROTOCOL_VERSION,
        info: { name: "acp-chat", version: "0" },
      });
      if (!current) return;
      following ??= resolveSession?.(hello);
      const resumed = Boolean(following);
      if (following) {
        await agent.request("session/resume", {
          sessionId: following,
          cwd,
          replayFrom: { type: "start" },
          _meta: sessionMeta,
        });
      } else {
        following = (await agent.request("session/new", { cwd, _meta: sessionMeta })).sessionId;
      }
      if (!current) return;
      live.current = { agent, sessionId: following };
      setOpenSession(following);
      setStatus("ready");
      if (!resumed && firstPrompt) await send(firstPrompt);
    }

    open().catch((failed: unknown) => {
      if (!current) return;
      setError(reason(failed));
      connection.close();
    });
    return () => {
      current = false;
      live.current = undefined;
      connection.close();
    };
  }, [url, cwd, sessionId, firstPrompt]);

  return {
    ...timeline,
    status,
    sessionId: openSession,
    error,
    send,
    cancel: () => {
      const at = live.current;
      void at?.agent.notify("session/cancel", { sessionId: at.sessionId }).catch(() => {});
    },
  };
}
