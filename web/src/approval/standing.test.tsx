import { describe, expect, it } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { ApprovalCard } from "./ApprovalCard";

// "Always allow this" (docs/design/outside-content-and-approvals.md): offered where the workbench says a rule
// may allow the request, and only where the card can add one.
const card = (standing: boolean, canStand: boolean) =>
  renderToStaticMarkup(
    <ApprovalCard
      event={{
        seq: 1,
        session: "s",
        kind: "approval",
        time: "",
        data: {
          id: "p1",
          standing,
          request: {
            request: {
              subtype: "can_use_tool",
              tool_name: "Bash",
              input: { command: "make test" },
            },
          },
        },
      }}
      agent="claude"
      lookup={() => undefined}
      reply={async () => {}}
      onInterrupt={() => {}}
      canStand={canStand}
    />,
  );

describe("always allow this", () => {
  it("is offered only where a rule may allow it and the card can add one", () => {
    expect(card(true, true)).toContain("Yes, and always allow this");
    expect(card(false, true)).not.toContain("always allow this");
    expect(card(true, false)).not.toContain("always allow this");
  });
});
