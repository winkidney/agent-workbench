import { useEffect, useState } from "react";
import { api } from "../lib/api";

// What holds a session in another client (docs/architecture.md#forks).
export type Holder = {
  kind: "process" | "client" | "workbench" | "shared" | "unknown" | "none";
  pid?: number;
  name?: string;
  session?: string;
  running: boolean;
  canEnd: boolean;
  message: string;
};

// The fields of a session the bar reads.
export type HeldSession = {
  id: string;
  status: string;
  readOnly?: boolean;
  archived?: boolean;
  recordMissing?: boolean;
  source?: string;
  parentId?: string;
};

// The bar shows for a session another client holds: not a subagent's
// transcript, an archived session or one whose record is gone.
export function heldElsewhere(s: HeldSession) {
  return (
    !!s.readOnly &&
    !s.archived &&
    !s.recordMissing &&
    s.source !== "subagent" &&
    !s.parentId &&
    (s.status === "external" || s.status === "external_running")
  );
}

// The question asked before ending it, or null when it cannot be ended
// here (the message says why).
export function endQuestion(h: Holder): string | null {
  if (!h.canEnd) return null;
  return (
    h.message +
    (h.running && (h.kind === "process" || h.kind === "client")
      ? "\n\nA turn is running there; ending it interrupts that turn."
      : "") +
    "\n\nEnd it? You can then continue here."
  );
}

export function ElsewhereBar({ session }: { session: HeldSession }) {
  // Kept for the session it was about: an end may take a minute, and the
  // page may show another session by then.
  const [state, setState] = useState({ id: "", note: "", busy: false });
  const held = heldElsewhere(session);
  const mine = state.id === session.id;
  const note = mine ? state.note : "";
  const busy = mine && state.busy;
  // Held again later: the last outcome no longer applies.
  useEffect(() => {
    if (held)
      setState((x) =>
        x.id === session.id && !x.busy ? { ...x, note: "" } : x,
      );
  }, [held, session.id]);
  if (!held && !note) return null;
  const id = session.id;
  const set = (note: string, busy: boolean) =>
    setState((x) => (x.id === id || !x.busy ? { id, note, busy } : x));
  const end = async () => {
    set("", true);
    const path = `sessions/${encodeURIComponent(id)}/`;
    try {
      const h = await api<Holder>(path + "holder");
      const q = endQuestion(h);
      if (q === null) return set(h.message, false);
      if (!window.confirm(q)) return set("", false);
      // Codex lets a session go a minute after its last client.
      set(
        h.kind === "client" || h.kind === "workbench"
          ? "Ending… Codex lets the session go in about a minute."
          : "Ending…",
        true,
      );
      // Only what was shown is ended (the server checks the PID).
      const done = await api<Holder>(path + "end-elsewhere", "POST", {
        pid: h.pid ?? 0,
      });
      set(done.message, false);
    } catch (e) {
      set(e instanceof Error ? e.message : String(e), false);
    }
  };
  return (
    <div className="elsewhere-bar" role="status">
      <span className="elsewhere-text">
        {note || "Active in another client"}
      </span>
      {held && (
        <button
          type="button"
          className="goal-action"
          disabled={busy}
          onClick={() => void end()}
        >
          {busy ? "Ending…" : "End there…"}
        </button>
      )}
    </div>
  );
}
