import { Button } from "./components/ui/button";
import type { Route } from "./lib/route";

// An address whose session or assistant is not here (docs/architecture.md#http-api).
export function NotFound({
  route,
  reason,
  onHome,
}: {
  route: Route;
  reason?: string;
  onHome: () => void;
}) {
  const what =
    route.kind === "session"
      ? "Session"
      : route.kind === "assistant"
        ? "Assistant"
        : "Page";
  return (
    <div className="empty-conversation not-found" role="alert">
      <p className="not-found-code" aria-hidden>
        404
      </p>
      <h1>{what} not found</h1>
      <p>
        {reason ? reason + ". " : ""}It may have been deleted, or the link is
        wrong.
      </p>
      <Button onClick={onHome}>Back to home</Button>
    </div>
  );
}
