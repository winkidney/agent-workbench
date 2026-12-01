import { describe, expect, it } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { NotFound } from "./NotFound";

const page = (el: React.ReactElement) =>
  renderToStaticMarkup(el).replace(/<[^>]+>/g, " ");

describe("NotFound", () => {
  it("names what is missing and offers the way home", () => {
    const home = () => {};
    expect(
      page(
        <NotFound route={{ kind: "session", id: "codex:x" }} onHome={home} />,
      ),
    ).toMatch(/404 .*Session not found .*link is\s+wrong\. .*Back to home/);
    expect(
      page(
        <NotFound
          route={{ kind: "assistant", dir: "nope" }}
          reason="no assistant nope"
          onHome={home}
        />,
      ),
    ).toMatch(/Assistant not found .*no assistant nope\. It may/);
    expect(
      page(<NotFound route={{ kind: "unknown" }} onHome={home} />),
    ).toMatch(/Page not found/);
  });
});
