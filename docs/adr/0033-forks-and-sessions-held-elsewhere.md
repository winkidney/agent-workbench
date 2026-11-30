# ADR 0033: Forks run in their own engine; a session held elsewhere can be ended there

- Date: 2026-11-30
- Status: accepted

## Context

`/fork` asked the source session's Codex engine for `thread/fork`. The new thread stayed loaded in that engine, which holds its writer lock (`thread-writer-locks/<id>.lock`), and a locked thread is a session another client holds: read only here until the source engine slept. A source at work (a goal, subagents) does not sleep for hours, and an idle one was put to sleep to free the fork. Claude sessions had no `/fork`.

A session held by another client (a terminal `codex` or `claude`, a `codex exec` run, the Codex app, another engine here) could only be followed read only until that client let go.

Checked with codex-cli 0.170 and Claude Code: an engine can fork a thread another engine is running, and holds the fork's lock itself; `deferGoalContinuation` carries the source's goal without starting it; a thread is unloaded, and its lock released, about a minute after its last subscriber leaves (`thread/unsubscribe` or a disconnect); a terminal `codex` (0.172) runs its threads on the Codex app's shared service, which holds the lock; `claude --resume <id> --fork-session --session-id <uuid>` forks under the given id, writing the new record with the first message.

## Decision

1. **A fork is made by the new session's own engine.** `/fork` (Codex and Claude) creates the session, with the source's settings and "<title> (fork)", and keeps the source's id until the fork has its own. Codex: the engine starts with `thread/fork` (`excludeTurns`, `deferGoalContinuation`) instead of `thread/start`, and the page opens the fork once Codex names it. Claude: the fork waits for its first message, sent by an engine started with `--resume <source> --fork-session --session-id <chosen>`; the source is kept as `fork:<id>` across restarts until then. The source session is not touched: a turn it is running goes on, and appears interrupted in the fork, as in the CLIs.
2. **What holds a session is found, and ended only when that ends nothing else.** Codex: the process holding the thread's flock (`/proc/locks` on Linux, `lsof` on macOS). Claude: the process registered for the session. Then:
   - a program holding only this session (a `codex` holding its own thread, `codex exec`, a terminal `claude`) is sent SIGTERM, and SIGKILL if it is still the holder after 8 seconds;
   - a shared app-server (the Codex app's service, an editor's) or a program holding several sessions is not ended. The codex programs whose command line names the thread (`codex resume <id>`) are, and the service lets the session go about a minute later; with none found, the page names the holder and closing the session there is the user's;
   - an engine of another session here unsubscribes from the thread, and lets it go about a minute later; that session keeps working.
   Windows cannot tell the holder; the page keeps "close it there".
3. **Only ending.** **End there…** asks first (saying a running turn will be interrupted) and leaves the session free: what to do next is the user's.

## Consequences

- Forks are usable at once, and forking no longer stops or waits for the source.
- A Claude fork shows its history from its first message on.
- Ending sends signals to the user's own processes only after a confirmation on the page; the holder is looked up again just before, so a reused PID is not signalled for a session it does not hold.
