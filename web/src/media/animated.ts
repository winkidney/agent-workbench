// Animated images in the viewer. A browser keeps one animation per image
// address: a GIF, PNG or WebP that plays a set number of times (WebP and
// GIF loop counts, APNG num_plays) and has played stays on its last frame
// for every later <img> of the same address, even a data: one with the
// same bytes. Each showing gets its own address instead, so it plays from
// the start, and Play again gives it another.

let shown = 0;

// restart gives a data: address a parameter of its own (data:image/webp;
// aw=3;base64,…), which the browser takes as another image. Other
// addresses are returned as they are.
export function restart(src: string): string {
  if (!src.startsWith("data:")) return src;
  shown++;
  return src.replace(/^data:([^;,]*)(;aw=\d+)?/, `data:$1;aw=${shown}`);
}

const ascii = (b: Uint8Array, at: number, s: string) => {
  for (let i = 0; i < s.length; i++)
    if (b[at + i] !== s.charCodeAt(i)) return false;
  return true;
};

const find = (b: Uint8Array, s: string, from = 0, to = b.length) => {
  for (let i = from; i + s.length <= to; i++) if (ascii(b, i, s)) return i;
  return -1;
};

// animated: whether an image file holds more than one frame: a WebP with
// the animation flag, a PNG with an acTL chunk before its image data, or
// a GIF with several frames (or a loop count).
export function animated(b: Uint8Array): boolean {
  if (ascii(b, 0, "RIFF") && ascii(b, 8, "WEBP")) {
    // VP8X's flags: 0x02 is "animation".
    return ascii(b, 12, "VP8X") && (b[20] & 0x02) !== 0;
  }
  if (b[0] === 0x89 && ascii(b, 1, "PNG")) {
    const data = find(b, "IDAT", 8);
    return find(b, "acTL", 8, data < 0 ? b.length : data) >= 0;
  }
  if (ascii(b, 0, "GIF8")) {
    if (find(b, "NETSCAPE2.0") >= 0) return true;
    // Graphic control extensions: one per frame that has one.
    let frames = 0;
    for (let i = 13; i + 2 < b.length; i++)
      if (b[i] === 0x21 && b[i + 1] === 0xf9 && b[i + 2] === 0x04)
        if (++frames > 1) return true;
  }
  return false;
}

// dataBytes: the bytes of a base64 data: address (the first ones are
// enough to tell), or null.
export function dataBytes(src: string, limit = 1 << 20): Uint8Array | null {
  const m = /^data:[^,]*;base64,/.exec(src);
  if (!m) return null;
  try {
    let body = src.slice(m[0].length, m[0].length + Math.ceil(limit / 3) * 4);
    body = body.slice(0, body.length - (body.length % 4));
    const text = atob(body);
    const out = new Uint8Array(text.length);
    for (let i = 0; i < text.length; i++) out[i] = text.charCodeAt(i);
    return out;
  } catch {
    return null;
  }
}
