import { useEffect, useState } from "react";
import { api } from "../../api/client";

export type SandboxAgent = {
  // The sandbox could not be had; why is logged, since it is not the reader's business.
  failed: boolean;
  // Where the sandbox's ACP agent is, once it answers.
  agent?: { url: string; dir: string };
  retry: () => void;
};

const wait = (ms: number) => new Promise((done) => setTimeout(done, ms));
const text = (value: unknown) => (typeof value === "string" ? value : "");

// A thread's sandbox, and the agent in it. The sandbox belongs to the thread, not to this page:
// coming back finds the same one.
export default function useSandboxAgent(threadId: string | undefined, repo: string): SandboxAgent {
  const [state, setState] = useState<Omit<SandboxAgent, "retry">>({ failed: false });
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    if (!threadId || !repo) return;
    let current = true;
    const fail = (why: string) => {
      console.warn(`Sandbox for thread ${threadId}: ${why}`);
      if (current) setState({ failed: true });
    };
    setState({ failed: false });

    async function start() {
      // The same key every time, so a thread has one sandbox however often its page opens.
      const made = await api.POST("/sandboxes", {
        params: { header: { "Idempotency-Key": `thread-${threadId}` } },
        body: { repo },
      });
      if (!made.data) return fail("it could not be created");

      while (current) {
        const opened = await api.GET("/sandboxes/{id}/agent", {
          params: { path: { id: made.data.id } },
        });
        if (opened.data) {
          if (current) setState({ failed: false, agent: { url: opened.data.url, dir: opened.data.dir } });
          return;
        }
        if (opened.response.status !== 503) {
          return fail(text(opened.error?.detail) || "it failed");
        }
        // Still coming up.
        await wait(2000);
      }
    }

    start().catch((error: unknown) => fail(error instanceof Error ? error.message : String(error)));
    return () => {
      current = false;
    };
  }, [threadId, repo, attempt]);

  return { ...state, retry: () => setAttempt((n) => n + 1) };
}
