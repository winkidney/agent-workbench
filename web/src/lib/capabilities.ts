// What each agent offers (models, efforts, modes, permissions, defaults), as
// last read, kept for the whole page: a session or the new-session form shows
// it at once and reads it again behind. The server answers from its own cache
// and pushes a "capabilities" event when a scheduled refresh changes it.

const kept = new Map<string, unknown>();
// The agent's latest answer from any place, for a place not seen yet.
const latest = new Map<string, unknown>();

const keyOf = (agent: string, cwd: string) => agent + "\n" + cwd;

export function cachedCapabilities<T>(
  agent: string,
  cwd: string,
): T | undefined {
  return (kept.get(keyOf(agent, cwd)) ?? latest.get(agent)) as T | undefined;
}

// Failed reads (the CLI missing or signed out) are not kept: the next read
// tries again rather than showing the error from a cache.
export function keepCapabilities(
  agent: string,
  cwd: string,
  meta: { error?: string },
) {
  if (meta.error) return;
  kept.set(keyOf(agent, cwd), meta);
  latest.set(agent, meta);
}

// Quotas are per agent (the account), not per place.
const quotas = new Map<string, Record<string, any>>();

export function cachedQuota(agent: string) {
  return quotas.get(agent);
}

export function keepQuota(agent: string, usage?: Record<string, any>) {
  if (usage) quotas.set(agent, usage);
}

export function forgetCapabilities() {
  kept.clear();
  latest.clear();
  quotas.clear();
}

export function capabilitiesPath(agent: string, cwd: string) {
  return `agents/${agent}/capabilities?cwd=${encodeURIComponent(cwd)}`;
}
