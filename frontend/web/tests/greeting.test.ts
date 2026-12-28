import assert from "node:assert/strict";
import test from "node:test";
import { greeting } from "../src/features/apps/greeting.ts";

test("greeting follows the time of day and how many things need the user", () => {
  assert.equal(greeting(2, 9), "Good morning. Two things need you.");
  assert.equal(greeting(1, 12), "Good afternoon. One thing needs you.");
  assert.equal(greeting(0, 18), "Good evening. Nothing needs you.");
  assert.equal(greeting(12, 23), "Good evening. 12 things need you.");
});
