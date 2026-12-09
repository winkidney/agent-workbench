# Routines

How the workbench sends messages and runs commands on a schedule, how agents schedule their own messages, and how a routine's work reaches the user.

## What a routine does

A routine sends a message, runs a command, or both.

- **A message only** goes to a session.
- **A command only** runs, and the workbench keeps what it printed.
- **Both:** the command runs first. If it fails, the run fails. If it prints nothing, nothing is sent and the run is skipped, so that a check that found nothing costs no agent turn. Otherwise the end of its output (4 KiB) is added to the message in a code fence.

Much recurring work needs no agent at all (a script that fetches something), and sending an agent a message only to learn that nothing happened costs tokens. The name "routine" keeps them apart from Codex `exec` sessions and Claude's own timers.

The schedule belongs to the workbench, not to an engine. The agents' own timers (Claude's `CronCreate`, `/loop`, `ScheduleWakeup`) live inside an engine process: they end when it sleeps, is restarted or the workbench stops, and only Claude has them. A routine outlasts all of that and works the same for every agent.

## Schedules

A routine runs on one of four schedules, in the computer's local time:

- **Once** at a time. It turns itself off after its time and is removed a week later.
- **Daily** at a time, on chosen weekdays (none chosen: every day).
- **Every** so many minutes, hours or days (`30m`, `2h`, `1d`), counted from when the schedule was last set.
- **Cron:** a standard five-field expression (`0 9 1 * *`) or a descriptor (`@weekly`).

A routine runs at most every 5 minutes; for a cron expression this is the shortest gap between two of its runs. Routines an agent makes run at most every 15 minutes.

## Missed runs

A run the workbench misses is skipped, not made up. When the workbench was not running or the computer slept, the next run is the next time due from now. A due time more than 5 minutes past is recorded as a skipped run ("missed"), so the heartbeat shows the gap.

A routine of a turned-off assistant does not run; a once routine records why it did not.

## Where a message goes

A message goes where a person's would.

- **To an existing session** it goes through the same queue as typed messages: sent at once when the session is free (waking its engine), queued behind a running turn otherwise.
- **To a new session each time,** in a chosen folder with a chosen agent.
- **To an assistant:** a per-task assistant gets a new session; a continuous assistant gets it in its ongoing conversation. A routine of an assistant can instead hand its message to a background run (see [Background routines](#background-routines)).

The message starts with `[Routine: <name>]` and a blank line, so the agent, the transcript (which shows it as a label) and any later reader know nobody typed it just now.

## Runs

Each time a routine is due makes a run. A run is `running` (its command), `waiting` (for the user's approval), `held` (for its assistant's turn), `sent` or `queued` (its message), and ends `done`, `failed`, `skipped` or `merged` (its output went out with another run).

- A message's run ends when the turn it started ends: done, or failed if the turn failed, was interrupted, or the engine stopped first.
- Runs are kept a month, at most 50 per routine, with their status, exit code and the last 16 KiB of output. A run that waits for approval or for its turn is kept until it is a month old, so that a half-hourly routine does not push it out.
- A sent run that never reports its end fails after a day.
- Runs still open when the workbench stops (a running command, a sent or queued message) end as failed when it starts again: session queues live in memory. Waiting and held runs survive a restart.

## Commands

A command runs like a terminal's, without one.

- It runs with `sh -lc` (the `ComSpec` shell on Windows) in its folder, with no input.
- It runs in its own process group (a Job Object on Windows), ended when it exits or its timeout passes: 10 minutes by default, at most 60.
- Its environment is a terminal's: the workbench's own, minus its service variables, with `TERM=dumb` and `NO_COLOR=1`.
- A routine whose command is still running skips its next run.
- A command line is at most 4096 bytes.

## Who makes routines

Routines get the same trust as terminals. Any signed-in device may make routines, including command routines, as any signed-in device may open a terminal. Settings → Routines lists every routine with its command, its target and who made it (the page, an assistant's file, or an agent's session).

Only the page and an assistant's files make command routines. Agents schedule messages only (see [Agents' own routines](#agents-own-routines)), so that text an agent read cannot leave a command running on a schedule.

## Routines in an assistant's files

`[[routines]]` in an assistant's `assistant.toml` (and the user's `[routines."<name>"]` in its `settings.toml`) are routines of that assistant: messages go to it, commands run in its folder. Each has one of `daily` (with `days`), `every`, `at` or `cron`, and a `message`, a `command`, or both. A routine is named by its assistant and name, so it keeps its runs and its switch across edits of the file. It is changed in the file, not in the page.

- `background = true` hands the message to a background run (it then needs a message).
- `approve = true` holds what the command printed for the user's approval (it needs a command and a message); `preview` names a file in the assistant's folder to look at first. See [Approval and the preview](#approval-and-the-preview).
- A command of an assistant's routine waits while a background run changes the repository, and the other way round (see [Outside content and approvals](outside-content-and-approvals.md#commands-and-background-runs-take-turns)).

## Agents' own routines

An assistant often knows that something needs a look later (a reply that may come tomorrow, a deadline next week), or that a task belongs to another assistant. Agents act on this with commands of the workbench binary, not tools:

- `routine add` (`--in 2h`, `--at "YYYY-MM-DD HH:MM"`, `--daily HH:MM [--days mon,fri]`, `--every 1d`, `--cron "0 9 1 * *"`; `--message`; `--to`), `routine list` and `routine rm <id>`.
- `assistant send <folder> "…"` hands a task to an assistant. The message is a tell: it starts with `[From another session: …]`, so the receiver knows who sent it.

Every engine the workbench starts has `AGENT_WORKBENCH_BIN`, `AGENT_WORKBENCH_DATA_DIR` and `AGENT_WORKBENCH_SESSION` in its environment, and the shared rules of the repository of assistants tell agents how to use the commands. Any agent that can run a shell command can use them, Claude or Codex, with no MCP server to keep. The same commands work from a terminal on this computer.

Limits:

- A routine an agent adds only sends a message: there is no way to give it a command.
- It runs at most every 15 minutes, and a session has at most 20 switched on. A message is at most 8 KiB.
- It is marked `agent:<session>` (`agent:cli` from a terminal). `routine rm` removes only such routines; the user's routines are changed in the page or in their file.
- `--to this` (the default) is the session the command runs in. In the folder of a continuous assistant it is the assistant, so that a reminder for tomorrow reaches tomorrow's topic. `--to` also takes an assistant's folder or a session id.
- A background Claude run cannot use the commands: it has no shell. The shared rules tell every background run to leave what needs another assistant in its `state/` for its next session.

## The local endpoint

The commands call `/api/local/*` on the running workbench. A request must come from this computer, carry the token from `<data dir>/agent-token` (mode 0600, made anew at every start, separate from the stop token), and have none of `Cf-Connecting-Ip`, `X-Forwarded-For`, `Forwarded` or `Origin`. The workbench may be reachable through a tunnel, and requests a tunnel on this computer forwards arrive from loopback; a tunnel or proxy adds those headers, and a page sends `Origin`. The path is handled before the host and sign-in rules, as the stop command's is.

Where the command cannot connect (Codex's sandbox refuses loopback connections), it falls back to a mailbox folder in the temporary directory, the user's alone, checked with the same token.

## An assistant's work takes turns

Each assistant has a lane for its routine work, so that its scheduled work never runs beside itself: three piled-up mail checks would otherwise sort into the same files and ask the user the same questions side by side.

- A routine run that hands work to an assistant, in a session or in the background, holds that assistant's lane from when it is sent until it ends (its turn ends, its background run finishes). A memory update holds the lane while it runs.
- A run that comes while the lane is held, or while an older run waits, is `held`. When the lane frees, the oldest held run goes, and every other held run of the same routine is merged into it.
- Who holds a lane is read from the runs in the store, so held runs outlast a restart. The scheduler sends them on its next tick.
- The lane stops waiting for a sent run whose session no longer has it (the session was deleted, or its engine exited without reporting the turn's end) after two minutes. It keeps waiting while the run's message is in the session's queue, including a queue paused after a failed turn, so that resuming it later does not run beside the next run.
- The assistant's card lists held runs with what they wait for (that routine's session opens from it), **Start now** (run the oldest beside it) and **Dismiss**. The heartbeat shows held runs as under way and merged runs as quiet.
- Sessions the user starts take no part: they neither wait nor make routines wait. A continuous assistant already gets its routine messages one after another in its ongoing conversation; the lane adds that its memory updates and background runs wait for them, and the other way round.
- A memory update that waits for a lane is not a run. If the workbench restarts meanwhile, it is lost, and the next topic's update covers what it would have read.

When runs are merged, the oldest carries the outputs of the others, oldest first, each under a `--- run of <time> ---` heading and cut to its own share of the 4 KiB hand-off, so that the newest does not push out the oldest. The others end as `merged`, without notifying.

## Approval and the preview

A routine can hold what its command printed until the user approves it. This keeps outside content, such as new mail, away from any agent until the user has seen it (see [Outside content and approvals](outside-content-and-approvals.md#outside-content-waits-for-the-user)).

- With `approve = true` (a command and a message), a run whose command printed something becomes `waiting`, notifies, and sends nothing. A waiting run survives restarts and is not pushed out by newer runs.
- `preview` names a file inside the assistant's folder that the command writes for the user. Only an assistant's file names one; the page cannot set it.
- **Approve** answers every waiting run of the routine at once: the oldest carries the outputs of the others, merged as above, and goes as one message, so approving three piled-up checks starts one conversation. **Dismiss** ends them all as skipped and sends nothing. A run is answered once; a second answer is refused. The per-run endpoints stay for pages loaded earlier.
- A standing approval can let a run go on by itself (see [Routine rules](outside-content-and-approvals.md#routine-rules)).

The workbench reads the preview itself, so the user sees it on any page, with or without a session:

- `GET /api/routines/{id}/preview` returns the preview file: only a regular file inside the assistant's folder after following links, up to 1 MB; 404 while it is not there yet.
- **Preview** on the assistant's card shows it below the card's buttons, rendered as Markdown with no HTML, and names the file's path.
- **Approve** stays off until the user has opened the preview for the runs now waiting; a newer waiting run turns it off again. **Dismiss** never waits: it sends nothing. This check is on the page only: `POST …/approve` still accepts a run whose preview nobody opened.
- A relative link to a `.md` file in the preview opens that file in place of the list, with **Back to the list** (which restores the scroll). `GET /api/routines/{id}/preview?file=<path>` serves it: only a `.md` file still inside the preview file's own folder after following links, a regular file up to 1 MB; anything else is refused, and a missing file is 404. The folder is the preview's, not the whole assistant's, so that a preview in `raw/mail/` reaches the mails but not the assistant's settings, scripts or state. Opening a file is not required to approve.
- Links in an opened file do nothing, and other links in the preview do nothing. A mail's file keeps its headers and body in one code block, so nothing in the mail becomes a live link, image or HTML.

## Reports

A message routine's reply is a report, shown until the user has seen it.

- The workbench keeps the last message of the turn a routine's message started (Claude's `result`, Codex's last agent message of its own thread), up to 8 KiB.
- Every routine message (not a background run's prompt) ends with a note from the workbench: the reply is shown to the user unless its last line is `[Nothing for you]`. A reply that ends so, or is empty, is kept but not shown. The transcript hides the note. Routine work often finds nothing (no mail, nothing due), and the user is told only when there is something to look at or do.
- Showing is the default: an agent that forgets the mark costs one extra report, not a missed one.
- A report for the user waits until seen. Its assistant's bell counts it, with the sessions that need the user and the runs waiting for approval, and so do the Assistants heading and the tab title. The assistant's card shows the reply itself under **Waiting for you**, with **Open** (its conversation) and **Dismiss**. Opening its conversation in a page in front counts as seen. A newer report of the same routine replaces an older unseen one.
- Reports are routine runs, pruned with them.

## Notifications

A routine is quiet unless it matters. Desktop notifications come only while the page is in the background.

- A failed run notifies.
- A message's run notifies when its report is for the user, with its first line. A reply with nothing for the user does not notify.
- A command-only run notifies only when its routine asks to hear about output and it printed some.
- A run that starts waiting for approval notifies.
- A background routine's run notifies when it changed something or failed.

## Background routines

`background = true` on a routine in an assistant's file hands the message, with what its command printed, to a background run in the assistant's folder instead of a session. Use it for outside content such as mail, so that it reaches an agent that can only edit files (Claude) or has no network (Codex). The run's `Summary:` line is the routine run's output. What a background run may change, and how it is committed and undone, is in [Outside content and approvals](outside-content-and-approvals.md#what-a-background-run-may-change).

## Trade-offs

- A schedule outlasts engines, sleep and restarts, but it needs the workbench running: there is no catch-up.
- A command routine is a scheduled shell command with the workbench user's rights, reachable from every signed-in device, including through a tunnel.
- Output may hold secrets. It stays in the workbench's database for a month and is sent only to signed-in pages, never cached.
- A message queued behind a long turn waits for it, as a typed one would. A queued message is lost (and its run fails) if the workbench restarts first.
- Anything running as the user on this computer can read the agent token and use the commands, as it could read the workbench's data anyway. The token keeps out requests that arrive over the network.
- An agent steered by outside content could schedule messages or message other assistants, but it cannot schedule commands.
- A conversation that waits for the user's answers can hold its assistant's lane for hours; the card says so and offers **Start now**.
- Whether a report needs the user is the agent's judgment. The mark is plain text, so a reply quoting it on its last line stays quiet. Every routine message carries one more sentence for the agent, and the memory an assistant writes from its conversations sees it too.
- The check that the preview was opened is on the page only.
- An assistant whose preview sits at the top of its folder lets the card open any `.md` file there (its `AGENTS.md`, its state). Put the preview in the folder its files live in.
