export type SseEvent = { event: string; data: string };

// Returns a function that takes the next text chunk and returns the events it completed.
export function createSseParser() {
  let buffer = "";
  return (chunk: string): SseEvent[] => {
    buffer += chunk;
    // shortcut: bare-CR line endings are not recognised, add them if a server ever sends them
    const blocks = buffer.split(/\r?\n\r?\n/);
    buffer = blocks.pop()!;
    const events: SseEvent[] = [];
    for (const block of blocks) {
      let event = "message";
      const data: string[] = [];
      for (const line of block.split(/\r?\n/)) {
        const colon = line.indexOf(":");
        if (colon === 0) continue;
        const field = colon < 0 ? line : line.slice(0, colon);
        const value = colon < 0 ? "" : line.slice(colon + 1).replace(/^ /, "");
        if (field === "event") event = value;
        if (field === "data") data.push(value);
      }
      if (data.length) events.push({ event, data: data.join("\n") });
    }
    return events;
  };
}
