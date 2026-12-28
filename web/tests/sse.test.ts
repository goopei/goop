import assert from "node:assert/strict";
import test from "node:test";
import { createSseParser } from "../src/sandbox/sse.ts";

const stream =
  'event: stdout\ndata: {"data":"hi\\n"}\n\n' +
  ': keep-alive\n\n' +
  'event: stderr\r\ndata: {"data":"oops"}\r\n\r\n' +
  'event:exit\ndata:{"exitCode":2}\n\n';
const expected = [
  { event: "stdout", data: '{"data":"hi\\n"}' },
  { event: "stderr", data: '{"data":"oops"}' },
  { event: "exit", data: '{"exitCode":2}' },
];

test("parses named events, CRLF, and skips comments", () => {
  assert.deepEqual(createSseParser()(stream), expected);
});

test("gives the same events however the stream is split into chunks", () => {
  for (let size = 1; size < stream.length; size++) {
    const parse = createSseParser();
    const events = [];
    for (let i = 0; i < stream.length; i += size)
      events.push(...parse(stream.slice(i, i + size)));
    assert.deepEqual(events, expected, `chunk size ${size}`);
  }
});

test("holds an unterminated event, joins data lines, defaults the name", () => {
  const parse = createSseParser();
  assert.deepEqual(parse("data: a\ndata: b\n"), []);
  assert.deepEqual(parse("\n"), [{ event: "message", data: "a\nb" }]);
});
