import { Pixels, PixelSvg } from "./pixel";

// The workbench's mark: three agents on a bench, 16×9 pixels. Claude's
// figure (C: eyes and legs, the sidebar's mascot shrunk to 5 wide), Codex's
// slate tile (X, a prompt and cursor cut out) and Antigravity's arch (A)
// sit on the bench (#).
export const CLAWD = ["CCCCC", "C.C.C", "CCCCC", "CCCCC", ".C.C."];
export const TILE = ["XXXXX", "XoXXX", "XXoXX", "XoXoX", "XXXXX"];
export const ARCH = [".AA.", "A..A", "AAAA", "A..A", "A..A"];
export const BENCH = [
  "################",
  ".#............#.",
  ".#............#.",
];
export const MARK_W = 16;
export const MARK_H = 9;
// Where each figure sits on the bench, left to right.
const SEATS = [
  { grid: CLAWD, x: 0 },
  { grid: TILE, x: 6 },
  { grid: ARCH, x: 12 },
];

const COLORS = {
  C: "var(--agent-claude)",
  X: "var(--agent-codex)",
  A: "var(--agent-agy)",
  "#": "currentColor",
};

// The wordmark's lowercase pixel font: 7 rows, ascenders in the first two.
export const GLYPHS: Record<string, string[]> = {
  w: [".....", ".....", "#...#", "#...#", "#.#.#", "#.#.#", ".#.#."],
  o: ["....", "....", ".##.", "#..#", "#..#", "#..#", ".##."],
  r: ["....", "....", "#.##", "##..", "#...", "#...", "#..."],
  k: ["#...", "#...", "#..#", "#.#.", "##..", "#.#.", "#..#"],
  b: ["#...", "#...", "###.", "#..#", "#..#", "#..#", "###."],
  e: ["....", "....", ".##.", "#..#", "####", "#...", ".###"],
  n: ["....", "....", "###.", "#..#", "#..#", "#..#", "#..#"],
  c: ["....", "....", ".###", "#...", "#...", "#...", ".###"],
  h: ["#...", "#...", "###.", "#..#", "#..#", "#..#", "#..#"],
};

// The letters of a word laid out with one pixel between them, and where
// each begins.
export function wordmark(word: string): { x: number; glyph: string[] }[] {
  let x = 0;
  return [...word].map((ch) => {
    const glyph = GLYPHS[ch];
    const at = { x, glyph };
    x += glyph[0].length + 1;
    return at;
  });
}

// The mark's parts. On the logo the figures hop in turn (and the cursor
// blinks) while the pointer is on it; while connecting (`arrive`) they drop
// onto the bench one by one, then hop.
function MarkParts({
  x = 0,
  y = 0,
  motion = "hop",
}: {
  x?: number;
  y?: number;
  motion?: "hop" | "arrive";
}) {
  return (
    <>
      {SEATS.map((seat, i) => (
        <g key={i} transform={`translate(${x + seat.x} ${y})`}>
          <g className={`px-${motion} px-${motion}-${i + 1}`}>
            <Pixels grid={seat.grid} palette={COLORS} />
            {seat.grid === TILE && (
              <Pixels
                grid={["X"]}
                palette={COLORS}
                x={3}
                y={3}
                className="px-cursor"
              />
            )}
          </g>
        </g>
      ))}
      <Pixels grid={BENCH} palette={COLORS} x={x} y={y + 6} />
    </>
  );
}

// Mark and wordmark, "workbench." with a coral full stop: the sidebar's
// header. 2 CSS pixels per pixel.
export function LogoLockup({ scale = 2 }: { scale?: number }) {
  const letters = wordmark("workbench");
  const last = letters[letters.length - 1];
  const textX = MARK_W + 3;
  const width = textX + last.x + last.glyph[0].length + 1 + 2;
  return (
    <PixelSvg
      w={width}
      h={MARK_H}
      scale={scale}
      label="Agent Workbench"
      className="logo"
    >
      <MarkParts />
      {letters.map((l, i) => (
        <Pixels
          key={i}
          grid={l.glyph}
          palette={{ "#": "currentColor" }}
          x={textX + l.x}
          y={2}
        />
      ))}
      <Pixels
        grid={["CC", "CC"]}
        palette={COLORS}
        x={width - 2}
        y={MARK_H - 2}
      />
    </PixelSvg>
  );
}

// The mark alone, in a square (16×16 at scale 1): the sign-in page.
export function LogoMark({
  scale = 2,
  label = "Agent Workbench",
}: {
  scale?: number;
  label?: string;
}) {
  return (
    <PixelSvg w={16} h={16} scale={scale} label={label} className="logo">
      <MarkParts x={0} y={3} />
    </PixelSvg>
  );
}

// Connecting to the workbench: the mark, its agents taking their seats.
export function LogoConnecting({ scale = 4 }: { scale?: number }) {
  return (
    <PixelSvg w={16} h={16} scale={scale} className="logo px-anim">
      <MarkParts x={0} y={3} motion="arrive" />
    </PixelSvg>
  );
}
