import { useEffect, useState } from "react";
import { api } from "../../lib/api";
import { Button } from "../ui/button";

export type OptionsRefreshState = {
  intervalMinutes: number;
  lastRefreshed?: string;
  refreshing: boolean;
};

export const REFRESH_CHOICES = [
  { minutes: 15, label: "Every 15 minutes" },
  { minutes: 30, label: "Every 30 minutes" },
  { minutes: 60, label: "Every hour" },
  { minutes: 180, label: "Every 3 hours" },
  { minutes: 1440, label: "Once a day" },
];

// Agent options: the models, efforts, modes and permissions the pills offer
// are kept by the workbench and read from each CLI again on this schedule,
// or now.
export function OptionsRefreshView({
  state,
  busy,
  error,
  onInterval,
  onReload,
}: {
  state?: OptionsRefreshState;
  busy?: boolean;
  error?: string;
  onInterval: (minutes: number) => void;
  onReload: () => void;
}) {
  const refreshing = !!state?.refreshing;
  const choices = REFRESH_CHOICES.some(
    (c) => c.minutes === state?.intervalMinutes,
  )
    ? REFRESH_CHOICES
    : state
      ? [
          ...REFRESH_CHOICES,
          {
            minutes: state.intervalMinutes,
            label: `Every ${state.intervalMinutes} minutes`,
          },
        ]
      : REFRESH_CHOICES;
  return (
    <section
      className="settings-section options-refresh"
      aria-label="Agent options"
    >
      <h3>Agent options</h3>
      <p className="subtle">
        The models, efforts, modes and permissions offered under the message box
        are kept and shown at once, then read from each agent again on this
        schedule.
      </p>
      <div className="options-refresh-row">
        <select
          aria-label="Read agent options again"
          value={state?.intervalMinutes ?? ""}
          disabled={!state || busy}
          onChange={(e) => onInterval(Number(e.target.value))}
        >
          {!state && <option value="">Loading…</option>}
          {choices.map((c) => (
            <option key={c.minutes} value={c.minutes}>
              {c.label}
            </option>
          ))}
        </select>
        <Button
          type="button"
          variant="outline"
          size="sm"
          disabled={!state || refreshing || busy}
          onClick={onReload}
        >
          {refreshing ? "Reloading options…" : "Reload options now"}
        </Button>
      </div>
      <p className="subtle" role="status">
        {refreshing
          ? "Asking each agent for its options…"
          : state?.lastRefreshed
            ? `Last read ${new Date(state.lastRefreshed).toLocaleString()}`
            : state
              ? "Not read on schedule yet"
              : ""}
      </p>
      {error && (
        <p role="alert" className="error-text">
          {error}
        </p>
      )}
    </section>
  );
}

export function OptionsRefresh({ open }: { open: boolean }) {
  const [state, setState] = useState<OptionsRefreshState>();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const fail = (e: unknown) =>
    setError(e instanceof Error ? e.message : String(e));
  useEffect(() => {
    if (!open) return;
    setError("");
    api<OptionsRefreshState>("options-refresh").then(setState).catch(fail);
  }, [open]);
  // While a reload runs, see when it ends.
  useEffect(() => {
    if (!open || !state?.refreshing) return;
    const timer = setInterval(() => {
      api<OptionsRefreshState>("options-refresh")
        .then(setState)
        .catch(() => {});
    }, 1000);
    return () => clearInterval(timer);
  }, [open, state?.refreshing]);
  const run = (call: Promise<OptionsRefreshState>) => {
    setBusy(true);
    setError("");
    call
      .then(setState)
      .catch(fail)
      .finally(() => setBusy(false));
  };
  return (
    <OptionsRefreshView
      state={state}
      busy={busy}
      error={error}
      onInterval={(minutes) =>
        run(
          api<OptionsRefreshState>("options-refresh", "PUT", {
            intervalMinutes: minutes,
          }),
        )
      }
      onReload={() =>
        run(api<OptionsRefreshState>("options-refresh", "POST", {}))
      }
    />
  );
}
