// The page's address (docs/architecture.md#http-api): what is on screen, so that opening it
// again shows the same thing. A session is /session/<id>; an assistant
// (its ongoing conversation, or the card for a new message to it) is
// /assistant/<dir>; anything else on screen is /.

export type Route =
  | { kind: "home" }
  | { kind: "session"; id: string }
  | { kind: "assistant"; dir: string }
  | { kind: "unknown" };

// Session ids carry the agent ("codex:…"): the colon stays readable.
const segment = (s: string) => encodeURIComponent(s).replace(/%3A/gi, ":");

export function routePath(r: Route): string {
  switch (r.kind) {
    case "session":
      return "/session/" + segment(r.id);
    case "assistant":
      return "/assistant/" + segment(r.dir);
    default:
      return "/";
  }
}

export function parseRoute(pathname: string): Route {
  const parts = pathname.split("/").filter((p, i) => i > 0 || p !== "");
  // "/" and "/index.html" are the home page; a trailing slash is allowed.
  if (parts.length && parts[parts.length - 1] === "") parts.pop();
  if (!parts.length || (parts.length === 1 && parts[0] === "index.html"))
    return { kind: "home" };
  if (parts.length !== 2 || !parts[1]) return { kind: "unknown" };
  let value: string;
  try {
    value = decodeURIComponent(parts[1]);
  } catch {
    return { kind: "unknown" };
  }
  if (parts[0] === "session") return { kind: "session", id: value };
  if (parts[0] === "assistant") return { kind: "assistant", dir: value };
  return { kind: "unknown" };
}

// What is on screen, as a route: a new message for an assistant, a new
// session, an assistant's ongoing conversation, or a session.
export function screenRoute(v: {
  active: string;
  composing: { assistant?: { dir: string } } | null;
  ongoingDir?: string;
}): Route {
  if (v.composing)
    return v.composing.assistant
      ? { kind: "assistant", dir: v.composing.assistant.dir }
      : { kind: "home" };
  if (v.ongoingDir) return { kind: "assistant", dir: v.ongoingDir };
  if (v.active) return { kind: "session", id: v.active };
  return { kind: "home" };
}

// The session the home page opens on loading, and "Back to home": the one
// most recently active (not a part of another), whatever order the list
// arrived in.
export function homeSession(
  list: { id: string; parentId?: string; updated?: string }[],
): string {
  let best: (typeof list)[number] | undefined;
  for (const s of list)
    if (!s.parentId && (!best || (s.updated ?? "") > (best.updated ?? "")))
      best = s;
  return best?.id ?? list[0]?.id ?? "";
}
