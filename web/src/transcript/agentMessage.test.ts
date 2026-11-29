import { describe, expect, it } from "vitest";
import { agentLabel } from "./agentMessage";

describe("agent messages", () => {
  it("reads who sent an ask, without the workbench's note", () => {
    expect(
      agentLabel(
        '[From another session: Moss: Today · message m-7f3a01 · reply expected]\n\nWhat is due?\n\n(Workbench: your last reply in this turn goes back to the sender as your answer, so write it for them. To answer separately or later: "$AGENT_WORKBENCH_BIN" reply m-7f3a01 "…")',
      ),
    ).toEqual({
      kind: "from",
      who: "Moss: Today",
      message: "m-7f3a01",
      expects: true,
      rest: "What is due?",
    });
  });
  it("reads a reply", () => {
    expect(
      agentLabel(
        "[Reply from Mail: Inbox · session codex:ab · to your message m-1]\n\nTwo mails.",
      ),
    ).toEqual({
      kind: "reply",
      who: "Mail: Inbox",
      message: "m-1",
      expects: false,
      rest: "Two mails.",
    });
  });
  it("leaves other text", () => {
    expect(agentLabel("[From another session: Old style]\n\nhi")).toBeNull();
    expect(agentLabel("hello")).toBeNull();
  });
});
