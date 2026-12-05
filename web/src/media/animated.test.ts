import { describe, expect, it } from "vitest";
import { animated, dataBytes, restart } from "./animated";

const bytes = (...parts: (string | number[] | Uint8Array)[]) =>
  new Uint8Array(
    parts.flatMap((p) =>
      typeof p === "string" ? [...p].map((c) => c.charCodeAt(0)) : [...p],
    ),
  );

const webp = (chunk: string, flags = 0) =>
  bytes("RIFF", [0, 0, 0, 0], "WEBP", chunk, [10, 0, 0, 0], [flags, 0, 0, 0]);

const PNG = [0x89, ...bytes("PNG"), 0x0d, 0x0a, 0x1a, 0x0a];

describe("animated", () => {
  it("tells animated WebP from still", () => {
    expect(animated(webp("VP8X", 0x02 | 0x10))).toBe(true);
    expect(animated(webp("VP8X", 0x10))).toBe(false);
    expect(animated(webp("VP8L"))).toBe(false);
  });
  it("finds APNG's acTL only before the image data", () => {
    expect(animated(bytes(PNG, "....IHDR....acTL....IDAT"))).toBe(true);
    expect(animated(bytes(PNG, "....IHDR....IDAT....acTL"))).toBe(false);
  });
  it("counts GIF frames", () => {
    const gce = [0x21, 0xf9, 0x04, 0, 0, 0, 0, 0];
    const head = bytes("GIF89a", [0, 0, 0, 0, 0, 0, 0]);
    expect(animated(bytes(head, gce, ",image"))).toBe(false);
    expect(animated(bytes(head, gce, ",one", gce, ",two"))).toBe(true);
    expect(animated(bytes(head, [0x21, 0xff, 0x0b], "NETSCAPE2.0"))).toBe(true);
  });
  it("leaves other files alone", () => {
    expect(animated(bytes([0xff, 0xd8, 0xff]))).toBe(false);
    expect(animated(new Uint8Array())).toBe(false);
  });
});

describe("restart", () => {
  it("gives each showing of a data: image its own address", () => {
    const src = "data:image/webp;base64,UklGRg==";
    const a = restart(src);
    const b = restart(a);
    expect(a).toMatch(/^data:image\/webp;aw=\d+;base64,UklGRg==$/);
    expect(b).toMatch(/^data:image\/webp;aw=\d+;base64,UklGRg==$/);
    expect(a).not.toBe(b);
  });
  it("keeps other addresses", () => {
    expect(restart("https://example.com/a.webp")).toBe(
      "https://example.com/a.webp",
    );
  });
});

describe("dataBytes", () => {
  it("decodes the start of a base64 data: address", () => {
    expect([...dataBytes("data:image/gif;base64,R0lGODlh")!]).toEqual([
      ...bytes("GIF89a"),
    ]);
    expect(dataBytes("data:image/svg+xml,<svg/>")).toBeNull();
    expect(dataBytes("/api/media?x")).toBeNull();
  });
});
