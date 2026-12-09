import { describe, expect, it } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { NewSession } from "./NewSession";
import type { Assistant } from "../lib/assistants";
import { emptyPrefs } from "../sidebar/tree";

const render = (
  assistant: Partial<Assistant>,
  installed?: Record<string, boolean>,
) =>
  renderToStaticMarkup(
    <NewSession
      sessions={[]}
      workspaces={[]}
      prefs={emptyPrefs()}
      assistant={
        {
          dir: "cr",
          path: "/a/cr",
          name: "CR",
          sessions: "per-task",
          ...assistant,
        } as Assistant
      }
      installed={installed}
      onCreated={() => {}}
    />,
  );

const radio = (html: string, name: string) =>
  html.match(new RegExp(`<button[^>]*aria-label="${name}"[^>]*>`))?.[0] ?? "";

describe("a request to an assistant (docs/usage.md#assistants)", () => {
  it("starts on its default agent and offers the others", () => {
    const html = render({ agent: "codex" });
    expect(radio(html, "Codex")).toContain('aria-checked="true"');
    expect(radio(html, "Claude")).toContain('aria-checked="false"');
    expect(radio(html, "Claude")).not.toContain("disabled");
  });

  it("offers only the agents its author made it for, and installed ones", () => {
    const html = render(
      { agent: "claude", agents: ["claude", "codex"] },
      { claude: true, codex: false, agy: true },
    );
    expect(radio(html, "Claude")).not.toContain("disabled");
    expect(radio(html, "Codex")).toContain("disabled");
    expect(radio(html, "Codex")).toContain("not installed");
    expect(radio(html, "Antigravity")).toContain("disabled");
    expect(radio(html, "Antigravity")).toContain("not made for it");
  });
});
