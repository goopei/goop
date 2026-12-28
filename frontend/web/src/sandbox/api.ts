import { api } from "../api/client";
import { createSseParser } from "./sse";

export type ExecEvent =
  | { type: "stdout" | "stderr"; text: string }
  | { type: "exit"; exitCode: number }
  | { type: "error"; message: string };

export class HttpError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

async function check(response: Response) {
  if (response.ok) return response;
  const body = await response.text();
  let detail = body;
  try {
    detail = JSON.parse(body).detail ?? body;
  } catch {
    // Not JSON; show the body as it is.
  }
  throw new HttpError(
    response.status,
    `${response.status} ${detail || response.statusText}`.trim(),
  );
}

export function post(path: string, body: unknown) {
  return fetch(path, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  }).then(check);
}

// The GitHub account this browser is signed in to, or null when it is not.
export async function getGitHubAccount(): Promise<string | null> {
  const response = await fetch("/api/connect/github");
  if (response.status === 404) return null;
  return (await (await check(response)).json()).account;
}

// repository is "owner/name" on GitHub, or empty for a bare sandbox.
export async function createSandbox(repository: string): Promise<string> {
  const { data, error, response } = await api.POST("/sandboxes", {
    body: { repo: repository },
  });
  if (!data)
    throw new HttpError(
      response.status,
      `${response.status} ${error?.detail || response.statusText}`.trim(),
    );
  return data.id;
}

// error is set when the status is "failed".
// shortcut: hand-written because the API does not return status yet; move to api.GET once it does.
export async function getSandbox(
  id: string,
): Promise<{ status: string; error?: string }> {
  const response = await fetch(`/api/sandboxes/${encodeURIComponent(id)}`);
  if (response.status === 404) return { status: "stopped" };
  return (await check(response)).json();
}

// Resolves once the stream delivered its final exit or error event.
export async function exec(
  id: string,
  command: string,
  onEvent: (event: ExecEvent) => void,
) {
  const response = await post(
    `/api/sandboxes/${encodeURIComponent(id)}/execs`,
    { command },
  );
  // TextDecoderStream keeps a multi-byte character split across chunks intact.
  const reader = response.body!.pipeThrough(new TextDecoderStream()).getReader();
  const parse = createSseParser();
  let finished = false;
  for (;;) {
    const { done, value } = await reader.read();
    if (done) break;
    for (const { event, data } of parse(value)) {
      const payload = JSON.parse(data);
      if (event === "stdout" || event === "stderr")
        onEvent({ type: event, text: payload.data });
      else if (event === "exit") onEvent({ type: event, exitCode: payload.exitCode });
      else if (event === "error") onEvent({ type: event, message: payload.message });
      else continue;
      finished = event === "exit" || event === "error";
    }
  }
  if (!finished) throw new Error("The stream ended before the command finished.");
}
