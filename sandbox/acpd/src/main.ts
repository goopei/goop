// acpd: the ACP server in each sandbox, proxying each connection to an ACP adapter. sandboxd runs it (`node acpd.mjs --port …`) and restarts it
// if it exits. Its flags are generated from sandbox/sandboxd/client, so the two cannot disagree.
import { acpdCommand } from "./flags.gen.ts";
import { createAcpdServer } from "./server.ts";

const { port } = acpdCommand().parse().opts();
createAcpdServer().listen(port, () => console.log(`acpd: serving ACP on :${port}/acp`));
