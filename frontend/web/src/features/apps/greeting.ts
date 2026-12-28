const COUNT_WORDS = ["Nothing", "One", "Two", "Three", "Four", "Five"];

/** Home headline, e.g. "Good morning. Two things need you." */
export function greeting(needsYou: number, hour: number) {
  const time = hour < 12 ? "morning" : hour < 18 ? "afternoon" : "evening";
  const count = COUNT_WORDS[needsYou] ?? String(needsYou);
  const things =
    needsYou === 0
      ? "Nothing needs you."
      : `${count} ${needsYou === 1 ? "thing needs" : "things need"} you.`;
  return `Good ${time}. ${things}`;
}
