// What Goop adds to ACP. ACP reserves `_meta` on every params and result object for extensions, and
// everything of ours sits under one key of it, `goop`. Each shape is a zod schema, so its type and
// the check acpd runs on what a client sent cannot drift. Clients import this file for the types.
import * as z from "zod";
import { RequestError } from "@agentclientprotocol/sdk/experimental/v2";

/** The one `_meta` key acpd reads and writes. */
export const META_KEY = "goop";

/** The agents acpd can run a session on. */
export const Engine = z.enum(["claude", "codex"]);
export type Engine = z.infer<typeof Engine>;

/**
 * Sent on a request that is not about a session its connection already has (`session/new`,
 * `session/resume`, `session/list`, …): the engine to send it to. ACP has no field for this.
 */
export const RouteMeta = z.object({ engine: Engine });
export type RouteMeta = z.infer<typeof RouteMeta>;

/**
 * On acpd's `initialize` response: the engines a client may name, and the sessions acpd is running,
 * which a client can `session/resume` to watch or carry on.
 */
export const InitializeMeta = z.object({
  engines: z.array(Engine),
  sessions: z.array(z.object({ sessionId: z.string(), engine: Engine })),
});
export type InitializeMeta = z.infer<typeof InitializeMeta>;

/** goopMeta wraps Goop's fields the way they travel: `{ cwd, _meta: goopMeta<RouteMeta>({ engine }) }`. */
export function goopMeta<T>(value: T): { [META_KEY]: T } {
  return { [META_KEY]: value };
}

const Carrier = z.looseObject({ _meta: z.record(z.string(), z.unknown()).nullish() }).nullish();

/**
 * readMeta returns Goop's fields from a params or result object, or undefined when it has none.
 * Fields that are there and wrong are `-32602` (Invalid params), never ignored.
 */
export function readMeta<T>(schema: z.ZodType<T>, carrier: unknown): T | undefined {
  const value = Carrier.safeParse(carrier).data?._meta?.[META_KEY];
  if (value === undefined) return undefined;
  const parsed = schema.safeParse(value);
  if (!parsed.success) throw RequestError.invalidParams({ issues: parsed.error.issues }, `_meta.${META_KEY}`);
  return parsed.data;
}
