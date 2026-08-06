import { describe, expect, it, vi } from "vitest";

import { emptyApp } from "./types";

describe("emptyApp", () => {
  it("creates a backwards-compatible shell configuration", () => {
    vi.stubGlobal("crypto", { randomUUID: () => "demo-id" });
    expect(emptyApp()).toMatchObject({
      id: "demo-id",
      launchMode: "shell",
      script: "",
      files: [],
      enableLogging: true,
      host: "localhost",
    });
    vi.unstubAllGlobals();
  });
});
