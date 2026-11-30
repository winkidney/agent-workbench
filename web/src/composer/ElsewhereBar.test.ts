import { describe, expect, it } from "vitest";
import {
  endQuestion,
  heldElsewhere,
  type HeldSession,
  type Holder,
} from "./ElsewhereBar";

const s = (over: Partial<HeldSession>): HeldSession => ({
  id: "codex:a",
  status: "external",
  readOnly: true,
  ...over,
});

describe("a session held in another client", () => {
  it("offers End there only when another client holds it", () => {
    expect(heldElsewhere(s({}))).toBe(true);
    expect(heldElsewhere(s({ status: "external_running" }))).toBe(true);
    for (const over of [
      { readOnly: false, status: "idle" },
      { archived: true },
      { recordMissing: true },
      { source: "subagent" },
      { parentId: "codex:p" },
      { status: "idle" },
    ])
      expect(heldElsewhere(s(over))).toBe(false);
  });

  it("asks before ending, or says why it cannot", () => {
    const h: Holder = {
      kind: "process",
      pid: 7,
      running: true,
      canEnd: true,
      message: "Codex in a terminal (pid 7) holds this session.",
    };
    expect(endQuestion(h)).toContain("interrupts that turn");
    expect(endQuestion({ ...h, running: false })).not.toContain("interrupts");
    expect(endQuestion({ ...h, kind: "shared", canEnd: false })).toBeNull();
  });
});
