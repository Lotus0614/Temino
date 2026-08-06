import { describe, expect, it } from "vitest";

import type { ProcessState } from "../types";
import { applyProcessStateEvent } from "./useProcessEvents";

const running: ProcessState = {
  id: "demo",
  status: "running",
  pid: 42,
  startedAt: "2026-08-05T00:00:00Z",
  exitCode: null,
  error: null,
  recentLogs: [],
};

describe("applyProcessStateEvent", () => {
  it("ignores output because logs use a dedicated store", () => {
    const states = [running];
    const next = applyProcessStateEvent(states, {
      type: "output",
      payload: {
        appId: "demo",
        entry: {
          sequence: 1,
          timestamp: "2026-08-05T00:00:01Z",
          stream: "stdout",
          text: "ready",
          replaceLast: false,
        },
      },
    });
    expect(next).toBe(states);
  });

  it("replaces a lightweight state snapshot", () => {
    const next = applyProcessStateEvent([running], {
      type: "stateChanged",
      payload: {
        ...running,
        status: "exited",
        pid: null,
        exitCode: 0,
        recentLogs: [
          {
            sequence: 1,
            timestamp: "2026-08-05T00:00:01Z",
            stream: "stdout",
            text: "ignored",
            replaceLast: false,
          },
        ],
      },
    });
    expect(next?.[0].status).toBe("exited");
    expect(next?.[0].exitCode).toBe(0);
    expect(next?.[0].recentLogs).toEqual([]);
  });
});
