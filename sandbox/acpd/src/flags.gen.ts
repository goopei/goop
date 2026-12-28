// Code generated from ACPD in sandbox/sandboxd/client by `go generate` there; DO NOT EDIT.
import { Command, InvalidArgumentError } from "@commander-js/extra-typings";

/** acpd's command line. Every option is required: sandboxd, which runs acpd, sets them all. */
export function acpdCommand() {
  return new Command("acpd")
    .requiredOption("--port <value>", "port to serve ACP on", parseInteger)
    .allowExcessArguments(false);
}

function parseInteger(value: string): number {
  const n = Number(value);
  if (value === "" || !Number.isInteger(n)) throw new InvalidArgumentError("not an integer");
  return n;
}
