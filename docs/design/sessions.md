# Sessions

How a session's conversation reaches the page and stays live, how Claude's records are read, how a plan continues, how forks and sessions held by other clients work, and the addresses sessions and assistants have.

## The live view

The workbench keeps every record in its event log under its session and streams them to the page. The page must apply them, and keep the stream open, whatever happens in between.

- **Live events are applied in batches that can be reset completely.** Incoming events are queued and applied once per animation frame; a frame is requested only when none is pending. Switching sessions or reloading the conversation's history resets the batch: it cancels the pending frame, empties the queue and forgets the frame, so the next event always schedules a new one. Otherwise an event could wait forever behind a frame that never runs. This matters most in a background tab, where browsers run no animation frames, so a frame is always pending there. A page that becomes visible again applies whatever waited (`web/src/transcript/frameBatch.ts`, `useTranscript.ts`).
- **A sent message stays on screen until the server's echo of it arrives.** It goes away early only if the send fails (its text returns to the composer) or the user switches sessions, so that a message never vanishes while its echo is queued.
- **The page never stops connecting.** A browser closes an event stream for good when a reconnect gets an HTTP error, for example from a proxy while the workbench restarts. When the stream is closed or fails, the page connects again by itself, waiting a little longer each time (1, 2, 5, 10, 20, then every 30 seconds) and starting over once connected. There is no state where it waits for the user; Retry only connects at once (`web/src/lib/connection.ts`).
- **A stalled stream is noticed and replaced.** A connection can die quietly (sleep, a network change) without the stream closing. The workbench sends a small `ping` event after 15 quiet seconds; a comment line would be invisible to the page. If nothing at all arrives for 45 seconds, the page opens a new stream. It also checks as soon as it becomes visible, comes back online or is restored from the back-forward cache, and reconnects at once if the stream has been quiet for 20 seconds.
- **Nothing is lost across a reconnect.** A new stream starts after the last event the page received, so the workbench sends what was missed from its log. Events that arrive twice change nothing, because the conversation is keyed by record.
- **An interruption is visible everywhere.** When live updates have been down for more than 5 seconds, a line at the top of the conversation says so, with Retry. It is in the conversation rather than only the sidebar's footer, so phones show it too.

## Claude records, live and from the transcript

Claude Code writes the same event two ways: as stream-json on a running CLI's stdout, and as a line of the session's transcript (JSONL). The shapes differ. A subagent's report is a `system/task_notification` with `handback_report` live; in the transcript it is a `queued_command` attachment whose `origin` says it is a peer message (taken in mid-turn), or a meta `user` record (between turns). A background task's end is a `task_notification` live, and a `queued_command` with `commandMode: "task-notification"` or a `user` record in the transcript.

- **One reader on the server.** `claudeView` (`internal/workbench/claude_records.go`) reads every Claude record before the page gets it, live and from the transcript (history pages, and the transcripts of sessions another client runs), so that the same event looks the same live and later. It makes:
  - `workbench_peer`: a message from another session or a subagent's report (`from`, `name` when known, `handback`, `body` as Markdown, taken out of the `<agent-message>` without the hand-back preamble when the origin does not carry it);
  - `workbench_task`: a background task the model was told had ended (`taskId`, `status`, `summary`, `toolUses`, `tokens`, `durationMs`, `detail`; a plain line such as a plugin's notice becomes the summary);
  - the user's own message taken in mid-turn, as a steered user record.

  Every other record passes as it is. The page renders these two record types and does not read the raw text.
- **The same key live and in the transcript.** After a turn, the page replaces its live view with the transcript's records only when the last live record is among them, and live and transcript records of one event have different uuids. So a subagent's report is keyed `peer:<task id>:<hash of its text>`: both shapes carry the task id and the text, and a resumed subagent reports again with the same id. Live shows only reports, because most other `task_notification`s never reach the model or the transcript. A task notification shows from the transcript, keyed by its record (`task:<uuid>`), once the turn's record replaces the live view.
- **Shapes not read are noticed.** A live record type outside the known list, and a `queued_command` of a mode or origin `claudeView` does not read, is logged once per process by its type only.
- **One set of cases for both sides.** `internal/workbench/testdata/claude` holds each event as written live and in the transcript. The Go test reads history from the transcript case and checks it against `<case>.view.json`, and checks that live shows the same records under the same keys. The page's test (`web/src/transcript/records.test.ts`) renders the same `view.json` files, and checks that a live report is replaced by the turn's record. A new record shape from the CLI is handled in `claude_records.go` with a case in `testdata/claude`; the page changes only for a new kind of line.

Codex needs none of this: its history (`thread/turns/list`) and its live records use the same items.

## Plan approval and the mode after it

When a Claude plan is approved, Claude Code asks how to go on: auto mode (offered first when the session was in auto mode before planning), auto-accept edits, or approve edits one by one. The plan request itself does not say which mode the session left, so the workbench works it out.

- **The mode before the plan is the one the session actually ran in**, taken from the first of (`planModeBefore` in `internal/workbench/manager.go`):
  1. the session's workbench setting, which is what the user chose here;
  2. the last permission mode Claude Code recorded for the session, other than plan, which is what it resumes in when the workbench names none (a session started in a terminal has no workbench setting);
  3. the workbench's default for new Claude sessions (auto unless changed).

  Reading the record costs one read of its last 256 KB, only when a plan asks for approval and the session has no permission setting. A permission chosen in the workbench always wins over the record.
- **When that mode is auto, the plan card offers auto mode first**, as Claude Code does.
- **Each choice says what it means**, because "auto-accept edits" is easily taken for automatic approvals: auto mode lets Claude decide what is safe to run; auto-accepting edits still asks before commands; approving edits asks for each.
- Each Yes takes the session out of plan mode with that permission setting.

## Forks

`/fork` (Codex and Claude) creates a new session with the source's settings, titled "Fork: <title>", and the fork is made by the new session's own engine. A fork made in the source's engine would stay loaded there, holding its writer lock, and so be read only here until that engine slept; a source at work may not sleep for hours.

- **Codex:** the new engine starts with `thread/fork` (`excludeTurns`, `deferGoalContinuation`) instead of `thread/start`, and the page opens the fork once Codex names it. A goal comes along but does not start until the user's first message there.
- **Claude:** the fork waits for its first message, sent by an engine started with `--resume <source> --fork-session --session-id <chosen>`. Until then the source is kept as `fork:<id>` across restarts. A Claude fork shows its history from its first message on.
- **The source is not touched.** A turn it is running goes on, and appears interrupted in the fork, as in the CLIs. Forks are usable at once, and forking neither stops nor waits for the source.

## Sessions held by another client

A session another client holds (a terminal `codex` or `claude`, a `codex exec` run, the Codex app, another engine here) is shown read only and followed live. **End there…** above the composer ends it there, when that ends nothing else (`internal/workbench/holder.go`).

- **What holds a session is found.** Codex: the process holding the thread's flock (`/proc/locks` on Linux, `lsof` on macOS). Claude: the process registered for the session. Windows cannot tell the holder; the page says to close the session there.
- **A program holding only this session** (a `codex` holding its own thread, `codex exec`, a terminal `claude`) is sent SIGTERM, and SIGKILL if it is still the holder after 8 seconds.
- **A shared app-server** (the Codex app's service, an editor's) **or a program holding several sessions is not ended.** The codex programs whose command line names the thread (`codex resume <id>`) are, and the service lets the session go about a minute later. With none found, the page names the holder and closing the session there is the user's.
- **An engine of another session here** unsubscribes from the thread and lets it go about a minute later; that session keeps working.
- **Only ending, and only after asking.** **End there…** asks first, saying a running turn will be interrupted, then leaves the session free: what to do next is the user's. The holder is looked up again just before ending it, so a reused PID is not signalled for a session it does not hold.

## Addresses

The page's address is what is on screen (`web/src/lib/route.ts`), so a reload or a new tab shows the same thing, a session can be bookmarked, and Back stays in the workbench.

- **A session** is `/session/<id>`, its id as the workbench names it, with the agent's colon left readable. **An assistant's ongoing conversation**, and the card for a new message to an assistant, is `/assistant/<folder>`. **The new session page** is `/`. An assistant's earlier topics are sessions like any other.
- **An assistant's address names the assistant, not a topic.** Opening it asks the workbench for the assistant as the sidebar does: its conversation of the moment, or a new message. A topic that ended stays reachable by its session address.
- **The user going somewhere adds to the history; the rest replaces.** Choosing a session (sidebar, notification, a link in a conversation, `/fork`), an assistant or a new session pushes an entry, so Back and Forward go between them. Loading the page, a Claude fork taking its own id, a deleted session's page and a new session getting its id replace the current entry. An unsaved edit in the preview panel keeps the page where it was on Back too.
- **Not found is the page's to say.** On loading, a session address the workbench's list lacks, an assistant the workbench refuses to open, or any other address shows "not found" with **Back to home**, which opens the most recently active top-level session, as loading `/` does. The address stays as it was, and a session the workbench finds later opens by itself. The server cannot answer 404 itself: whether a session exists is known only to a signed-in page, and a browser that is not paired yet keeps its address, which opens once it is.
- The server answers any address outside `/api/` and `/assets/` with the page's HTML, typed as such.

## Trade-offs

- A quiet stream carries a 30-byte `ping` every 15 seconds, about 7 KB an hour.
- A workbench that is down is retried every 30 seconds for as long as the page is open.
- While a tab is hidden, live events wait in memory and are applied together when it is shown.
- Live task notifications other than subagent reports show only after the turn, from the transcript.
- Ending a holder sends signals to the user's own processes, only after a confirmation on the page.
- Links to sessions and assistants can be kept and shared between the user's own browsers; they open nothing for anyone who cannot sign in. Session ids appear in addresses, so in the browser's history; they were already in the page's requests.
