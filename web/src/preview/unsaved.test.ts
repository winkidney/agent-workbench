import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { markUnsaved, mayLeave } from "./unsaved";

describe("unsaved changes", () => {
  const panel = Symbol("panel");
  const dialog = Symbol("dialog");
  let ask: ReturnType<typeof vi.fn>;
  const listeners = new Set<unknown>();
  beforeEach(() => {
    ask = vi.fn(() => false);
    vi.stubGlobal("confirm", ask);
    vi.stubGlobal("window", {
      addEventListener: (_: string, f: unknown) => listeners.add(f),
      removeEventListener: (_: string, f: unknown) => listeners.delete(f),
    });
  });
  afterEach(() => {
    markUnsaved(panel, null);
    markUnsaved(dialog, null);
    vi.unstubAllGlobals();
  });

  it("keeps one editor's mark when another opens and closes", () => {
    markUnsaved(panel, "notes.md");
    markUnsaved(dialog, null);
    expect(listeners.size).toBe(1);
    expect(mayLeave(dialog)).toBe(true);
    expect(ask).not.toHaveBeenCalled();
    expect(mayLeave()).toBe(false);
    expect(ask).toHaveBeenCalledWith(
      "Discard your unsaved changes to notes.md?",
    );
  });

  it("asks about the editor named, and discarding clears only it", () => {
    ask.mockReturnValue(true);
    markUnsaved(panel, "notes.md");
    markUnsaved(dialog, "snippets.md");
    expect(mayLeave(dialog)).toBe(true);
    expect(ask).toHaveBeenLastCalledWith(
      "Discard your unsaved changes to snippets.md?",
    );
    expect(mayLeave(dialog)).toBe(true);
    expect(ask).toHaveBeenCalledTimes(1);
    expect(listeners.size).toBe(1);
    expect(mayLeave()).toBe(true);
    expect(ask).toHaveBeenCalledTimes(2);
    expect(listeners.size).toBe(0);
  });
});
