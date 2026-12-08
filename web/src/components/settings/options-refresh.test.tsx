import { afterEach, describe, expect, it } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { OptionsRefreshView } from "./OptionsRefresh";
import {
  cachedCapabilities,
  cachedQuota,
  forgetCapabilities,
  keepCapabilities,
  keepQuota,
} from "../../lib/capabilities";

const noop = () => {};

describe("Agent options in Settings", () => {
  it("offers the schedule and a reload", () => {
    const html = renderToStaticMarkup(
      <OptionsRefreshView
        state={{
          intervalMinutes: 30,
          lastRefreshed: "2026-12-08T10:00:00Z",
          refreshing: false,
        }}
        onInterval={noop}
        onReload={noop}
      />,
    );
    expect(html).toContain("Agent options");
    expect(html).toMatch(/<option value="30" selected="">Every 30 minutes/);
    expect(html).toContain("Reload options now");
    expect(html).toContain("Last read");
  });
  it("shows a reload under way, and an interval set elsewhere", () => {
    const html = renderToStaticMarkup(
      <OptionsRefreshView
        state={{ intervalMinutes: 45, refreshing: true }}
        onInterval={noop}
        onReload={noop}
      />,
    );
    expect(html).toContain("Reloading options…");
    expect(html).toMatch(/<option value="45" selected="">Every 45 minutes/);
    expect(html).toMatch(/<button[^>]*disabled/);
  });
});

describe("capabilities kept for the page", () => {
  afterEach(forgetCapabilities);
  it("answers a place from itself, or the agent's latest elsewhere", () => {
    expect(cachedCapabilities("agy", "/a")).toBeUndefined();
    keepCapabilities("agy", "/a", { models: ["a"] } as never);
    keepCapabilities("agy", "/b", { models: ["b"] } as never);
    expect(cachedCapabilities("agy", "/a")).toEqual({ models: ["a"] });
    expect(cachedCapabilities("agy", "/new")).toEqual({ models: ["b"] });
    expect(cachedCapabilities("codex", "/a")).toBeUndefined();
  });
  it("does not keep a failed read", () => {
    keepCapabilities("codex", "/a", { error: "not signed in" });
    expect(cachedCapabilities("codex", "/a")).toBeUndefined();
    keepQuota("codex", { used: 1 });
    keepQuota("codex", undefined);
    expect(cachedQuota("codex")).toEqual({ used: 1 });
  });
});
