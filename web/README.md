# Goop frontend

React + TypeScript + Vite UI with plain CSS. On the home page you pick one of your GitHub
repositories in the composer and type what you want; that creates a thread and opens it. It needs
the backend (see [Start a thread](#start-a-thread)). The signed-in home's apps, `terminal` and
`takeout` are still canned.

## Run and check

Use Node.js 24. From `web/`:

```bash
npm ci
npm run dev       # Vite on :5173; proxies /api to the backend on :8080
npm test          # Greeting, mock shell, wing physics, SSE parsing
npm run typecheck # TypeScript without generating assets or a bundle
npm run build     # Export artwork, check types, and build dist/
npm run preview   # Serve the standalone built frontend
```

Vite refreshes source changes automatically. Wing artwork changes also need
`npm run assets` while the server is running. `dev` and `build` export artwork
when they start. `node_modules/` and `dist/` are disposable generated output.
Extra Vite options can be passed through, for example `npm run dev -- --port 5174`.

## Design studies

With Vite running, open `/conversation-studies.html` to compare conversation layouts. It runs
without the backend and is separate from the production entry point.

## Sandbox page

With Vite running, open `/sandbox.html`. It first asks you to sign in with
GitHub (once per browser), then lets you create a sandbox, optionally with a GitHub repository cloned into it, and run shell
commands in it, with output streamed as it arrives. It needs the backend on
`:8080` (`make -C server/api-server/deploy dev` from the repo root); Vite proxies `/api`
to it with the prefix stripped. A sandbox expires after about ten minutes, and
the page then offers to create another. Like the design studies, the page is
dev-only: `npm run build` does not include it.

## SQL page

With Vite and the backend running, open `/sql.html` to run SQL against the
backend's database and see the result as a table (Cmd or Ctrl+Enter runs it).
One statement at a time, at most 1000 rows. It works only while
`dev.sql_console` is on in `server/api-server/deploy/config.yml`, and is dev-only like
the sandbox page.

## ACP chat

`src/features/acp/` is a chat with any ACP v2 agent over WebSocket, on the official SDK
(`@agentclientprotocol/sdk`, the version acpd pins): `<AcpChat url cwd />` resumes or starts one
session, shows its messages and tool calls, and prompts it. Nothing in it knows about Goop; what an
agent needs beyond ACP (acpd's engine) is passed in as `sessionMeta`. A thread's page is this chat
on its sandbox's agent.

With Vite running, open `/acp.html` to use it against any agent, with no backend or sandbox: for a
local acpd see "A real agent, locally" in `../sandbox/acpd/README.md` (`ws://127.0.0.1:3901/acp`). The
session's id is kept in the page's address, so a reload resumes and replays it. Dev-only like the
sandbox page.

## Start a thread

Needs the backend (`make -C server/api-server/deploy dev` from the repo root), which also runs the worker
that brings sandboxes up.

1. The chip in the composer shows the repository the work is on. The first time, it asks you to
   connect GitHub.
2. Click the chip to choose another: type to filter, Enter picks the first match, arrows move,
   Escape closes. The choice is remembered in this browser.
3. Type what you want and press Enter. The thread opens, showing the repository and your prompt.
   Its id is in the URL (`?thread=<id>`), so a reload keeps it. The wordmark goes home.
4. The page creates a sandbox for the thread with the repository cloned in it (minutes the first
   time for a repository, while its image builds), then starts a Claude Code session in it and
   sends your prompt. One row says what is happening while the sandbox starts; then the
   conversation appears, with a composer under it to reply. The stop button cancels a running turn.

The agent works in the sandbox whether or not the page is open. Reopening the thread connects to
the same session and replays what it said. The sandbox itself pauses a few minutes after the last
connection closes, which stops the agent until the thread is opened again.

## Where to change things

Paths below are relative to `web/` unless otherwise marked. Shared colors live
in the theme; local spacing and sizing live with the component.

| Change | Edit here |
| --- | --- |
| Colors, page gradient, glass surfaces, attachment colors | `src/styles/theme.css` |
| Font family and document defaults | `src/styles/global.css` |
| Visual timing/easing | `src/styles/motion.ts` |
| Composer width, home wings, page spacing, transitions | `src/app/App.css` |
| Composer styling, controls, attachments | `src/features/chat/ChatComposer/ChatComposer.css` |
| Animated prompt suggestions | `src/features/chat/ChatComposer/placeholder.ts` |
| Typing/erasing behavior | `src/features/chat/ChatComposer/AnimatedPlaceholder.tsx` |
| Textarea sizing and focus | `src/features/chat/ChatComposer/useComposerTextarea.ts` |
| The home composer that starts a thread | `src/features/threads/StartComposer.tsx` |
| The repo chip and its menu | `src/features/threads/RepoPicker.tsx` |
| An opened thread | `src/features/threads/ThreadView.tsx` |
| Their styles | `src/features/threads/threads.css` |
| Signed-in home (`/?signed-in`): apps list, rows, buttons | `src/features/apps/AppList/`; canned apps in `src/features/apps/MockApps.tsx` |
| Wing spring behavior | `src/components/Wings/wingSpring.ts` |
| Wing presentation | `src/components/Wings/Wings.css` |
| Wing shape and glass colors | `src/assets/graphics/wingArtwork.ts`, then `npm run assets` |
| Theme toggle | `src/app/theme/ThemeToggle.css` |
| Favicon | `src/assets/graphics/wing-loop.svg`, then `npm run assets` |

Visual durations are in milliseconds. CSS timing variables derive from the motion
module and inherit from the app shell. Responsive overrides are near the bottom of each
stylesheet.

## Organization and responsibilities

`src/features/threads/` owns starting and showing threads. `StartComposer` puts `RepoPicker`
(which lists `GET /repos`) in the composer's bar and calls `POST /threads` with the repo and the
prompt. `ThreadView` reads a thread with `GET /threads/{id}`, and `useSandboxAgent` finds its agent: `POST /sandboxes`
(the thread's id as the idempotency key), then `GET /sandboxes/{id}/agent` until the agent is up.
The conversation is `AcpChat` (`src/features/acp/`, see [ACP chat](#acp-chat)) on that agent. The API's types are generated: see
`src/api/client.ts`. The composer lives under `src/features/chat/`.

Entrances advance on completion events. Reduced motion skips them, and animated
placeholder/wing loops pause while the document is hidden. Timing is centralized in
`src/styles/motion.ts`.

## Artwork and design references

See the [graphics guide](src/assets/graphics/README.md) for editable versus generated
assets, [example photo notes](public/examples/README.md) for attribution, and
[original conversation notes](../docs/conversation-design.md) for the initial visual
intent. Keep generated wing SVGs and `public/favicon.svg` in sync using
`npm run assets`; edit their sources rather than generated copies.
