import { describe, expect, it } from "vitest";

import type { LogEntry } from "../types";
import { applyLogEntries, mergeLogSnapshot } from "./logs";

const entry = (sequence: number, text: string, replaceLast = false): LogEntry => ({
  sequence,
  timestamp: `2026-08-05T00:00:${String(sequence).padStart(2, "0")}Z`,
  stream: "stderr",
  text,
  replaceLast,
});

describe("applyLogEntries", () => {
  it("replaces the last line from the same stream", () => {
    const logs = applyLogEntries(
      [entry(1, "0%"), { ...entry(2, "message"), stream: "stdout" }],
      [entry(3, "50%", true)],
    );
    expect(logs.map((item) => item.text)).toEqual(["50%", "message"]);
  });

  it("merges events newer than a fetched snapshot", () => {
    const logs = mergeLogSnapshot([entry(4, "50%", true)], [entry(3, "old", true), entry(5, "100%", true)]);
    expect(logs).toEqual([entry(5, "100%", true)]);
  });
});
