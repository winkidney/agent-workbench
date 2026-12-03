import { afterEach, describe, expect, it, vi } from "vitest";
import { api, refusal } from "./api";

describe("refusal", () => {
  it("reloads for the server's own pages to other devices", () => {
    for (const [status, kind] of [
      [401, "sign-in"],
      [403, "off"],
      [429, "limited"],
    ] as const)
      expect(refusal(status, new Headers({ "X-Workbench-Access": kind }))).toBe(
        "reload",
      );
  });
  it("asks for the pairing code when the session ended", () => {
    expect(refusal(401, new Headers())).toBe("pair");
  });
  it("leaves other errors to the caller", () => {
    expect(refusal(403, new Headers())).toBeUndefined();
    expect(refusal(500, new Headers())).toBeUndefined();
    expect(refusal(200, new Headers())).toBeUndefined();
  });
});

describe("api", () => {
  afterEach(() => vi.unstubAllGlobals());
  const answer = (body: string | null, status = 200) =>
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => new Response(body, { status })),
    );
  it("reads JSON", async () => {
    answer('{"ok":true}');
    expect(await api("x")).toEqual({ ok: true });
  });
  // POST routines/{id}/seen answers 204: r.json() threw the browser's
  // JSON parse error, shown on the assistant's card.
  it("takes an answer without a body", async () => {
    answer(null, 204);
    expect(await api("routines/r/seen", "POST")).toBeUndefined();
  });
  it("throws the server's error text", async () => {
    answer("routine not found", 400);
    await expect(api("x")).rejects.toThrow("routine not found");
  });
});
