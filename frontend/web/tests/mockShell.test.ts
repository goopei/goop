import assert from "node:assert/strict";
import test from "node:test";
import { runCommand } from "../src/features/terminal/mockShell.ts";

test("mock shell answers known commands, normalizes spacing, and handles clear, exit and unknowns", () => {
  assert.equal(runCommand("  git   status ").lines[0].text, "On branch main");
  assert.deepEqual(runCommand("   "), { lines: [] });
  assert.equal(runCommand("clear").clear, true);
  assert.equal(runCommand("exit").exit, true);
  assert.equal(runCommand("rm -rf /").lines[0].text, "rm: command not found");
});
