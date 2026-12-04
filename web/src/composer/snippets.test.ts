import { describe, expect, it } from "vitest";
import {
  parseSnippets,
  snippetItems,
  snippetRoute,
  snippetTrigger,
  type Snippet,
} from "./snippets";

const file = `# Snippets

Text before the first snippet is the file's own.

## review
> Review strictly
Review the changes, most severe first.

Cite file:line.

## fence
\`\`\`sh
## a comment in a code block
make test
\`\`\`
~~~
## also inside
~~~

## review
A second review: the first wins.

## empty
> Only a description

##   spaced name ##
text\r
`;

describe("parseSnippets", () => {
  const s = parseSnippets(file);
  it("reads each ## section as a snippet, the first of a name only", () => {
    expect(s.map((x) => x.name)).toEqual(["review", "fence", "spaced name"]);
  });
  it("takes a first > line as the description and keeps the rest as it is", () => {
    expect(s[0]).toEqual({
      name: "review",
      description: "Review strictly",
      body: "Review the changes, most severe first.\n\nCite file:line.",
    });
    expect(s[2]).toEqual({ name: "spaced name", body: "text" });
  });
  it("leaves ## inside code blocks in the text", () => {
    expect(s[1].body).toBe(
      "```sh\n## a comment in a code block\nmake test\n```\n~~~\n## also inside\n~~~",
    );
  });
  it("strips a closing # run only after a space", () => {
    expect(parseSnippets("## C#\nx\n## D ##\ny\n").map((x) => x.name)).toEqual([
      "C#",
      "D",
    ]);
  });
  it("lists nothing for a file without snippets", () => {
    expect(parseSnippets("# Snippets\n\nNone yet.\n")).toEqual([]);
  });
});

describe("snippetTrigger", () => {
  it("opens after /s and a space, on a single line", () => {
    expect(snippetTrigger("/s ", 3)).toEqual({ query: "" });
    expect(snippetTrigger("/s rev", 6)).toEqual({ query: "rev" });
    expect(snippetTrigger("/s two words", 5)).toEqual({ query: "two words" });
  });
  it("stays closed otherwise", () => {
    for (const t of ["/s", "/snippets", "/sx ", " /s x", "//s x", "/s x\ny"])
      expect(snippetTrigger(t, t.length)).toBeNull();
    expect(snippetTrigger("/s x\ny", 3)).toBeNull();
  });
});

describe("snippetRoute", () => {
  it("never lets /s through, and /snippets edits", () => {
    expect(snippetRoute("/s")).toEqual({ kind: "snippet", query: "" });
    expect(snippetRoute(" /s  rev ")).toEqual({
      kind: "snippet",
      query: "rev",
    });
    expect(snippetRoute("/s a\nb")).toEqual({ kind: "snippet", query: "a\nb" });
    expect(snippetRoute("/snippets")).toEqual({ kind: "edit" });
    expect(snippetRoute("/snippets later")).toEqual({ kind: "edit" });
  });
  it("leaves other text alone", () => {
    for (const t of ["/snippetsx", "/sx", "//s x", "/status", "hi /s x"])
      expect(snippetRoute(t)).toBeNull();
  });
});

describe("snippetItems", () => {
  const list: Snippet[] = [
    { name: "commit", body: "Write the commit message." },
    { name: "review-strict", description: "Strict", body: "Be strict." },
    { name: "review", body: "Review it.\nSecond line." },
    { name: "plan", description: "Plan a review first", body: "Plan." },
    { name: "misc", body: "Ask for a REVIEW of …" },
  ];
  it("ranks name, its start, inside it, description, then text", () => {
    expect(snippetItems(list, "review").map((i) => i.name)).toEqual([
      "review",
      "review-strict",
      "plan",
      "misc",
    ]);
    expect(snippetItems(list, "strict").map((i) => i.name)).toEqual([
      "review-strict",
    ]);
  });
  it("lists every snippet for no query, and up to the limit for one", () => {
    const many = Array.from({ length: 80 }, (_, i) => ({
      name: "s" + i,
      body: "x",
    }));
    expect(snippetItems(many, "")).toHaveLength(80);
    expect(snippetItems(many, "s")).toHaveLength(60);
  });
  it("lists all in file order for no query, with the text to insert", () => {
    const items = snippetItems(list, "");
    expect(items.map((i) => i.name)).toEqual(list.map((s) => s.name));
    expect(items[2]).toEqual({
      name: "review",
      description: "Review it.",
      badge: "snippet",
      insert: "Review it.\nSecond line.",
    });
    expect(items[1].description).toBe("Strict");
  });
});
