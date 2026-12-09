# Moss and memory

How Moss, the personal assistant, ships with Agent Workbench and updates, how the repository of assistants is backed up and kept committed, and how background runs, the wiki and the weekly tidy keep what assistants learn, small and approved.

## Moss's definition and the user's data

Moss should work as soon as Agent Workbench is installed, and the workbench stays one binary. Moss's **definition** is embedded in the binary, in `internal/workbench/assistant`:

- its procedure (`moss/AGENTS.md`, copied to `main/AGENTS.md`) and its tools with their tests (`moss/tools/`: `repo_sync.py`, `memory_report.py`, `work_digest.py`, copied to `main/tools/`);
- the shared rules (`root/AGENTS.md`, copied to the top `AGENTS.md`, with a placeholder for the language line);
- the shared skills (`create-assistant`, `help`, `start-session`, in `.agents/skills/`);
- the shared tools (`shared/tools/secret.py`, `shared/tools/private_check.py`, with their tests);
- the workbench's block in the user's global agent rules ([computers-and-private-words.md](./computers-and-private-words.md#the-global-agent-rules)).

Everything else of Moss's is the user's and never leaves their repository: its `assistant.toml` and `settings.toml` (name, agent, card, routines), `AGENTS.local.md`, `state/`, `log.md`, `raw/` and the wiki. Moss and the shared rules come with Agent Workbench, not from a catalog.

The repository's files are copied, not linked to a checkout, because a link would not ship in the binary, would break on other computers once the repository syncs, and would let personal content reach a public repository.

## Moss updates with each version

At each start and reload, the workbench compares every definition file in the repository with this version's:

- A missing file, or one the user left as shipped, is written with the new version.
- A file the user changed is kept and listed. Settings → Assistants then offers **Use the new version** or **Keep mine**. A version the user declined is not offered again; a later one is.
- What was shipped is remembered as digests in the `moss` setting, so the workbench can tell a shipped file from a changed one.

The tools under `main/` are written only when Moss exists (`main/assistant.toml`). Moss's routines come from the template when Moss is set up; a Moss made earlier gets a new routine only when the user or Moss adds it to `main/assistant.toml`.

## Moss export

`agent-workbench moss export --to <checkout>` (or asking Moss) copies only the definition files into an agent-workbench checkout. The maintainer reviews `git diff` there and commits, so that improvements made while using Moss reach Agent Workbench through a reviewed commit, never by themselves.

- The language rule goes back to its placeholder.
- A file that looks like it holds a credential stops the export, and so does one that holds one of the user's private words ([computers-and-private-words.md](./computers-and-private-words.md#where-private-words-are-checked)). Nothing after it is copied.
- Of the global rules, only the workbench's block goes back; the user's own rules stay home.

## Moss in the template

The binary carries no ready-made assistants besides Moss: ready-made ones install from catalogs, and the user's own live in their repository. Every assistant starts from one template ([assistants.md](./assistants.md#making-new-assistants)); Moss is its main variant: one ongoing conversation, `memory = "wiki"`, `ready = true`, and three routines: Daily check at 08:30, Weekly tidy on Sundays at 10:00 and Repository sync at 22:00. Every assistant but `main` ignores `raw/`; `main` keeps `raw/sessions/` in git, since those records are the wiki's sources.

Every assistant can schedule messages (`routine add`), read the shared wiki, and hand what lasts to Moss with `agent-workbench tell main "Remember: …"`. Only the assistant with `memory = "wiki"` edits the wiki, and each assistant owns its folder.

## Moss's welcome

When setup makes Moss, the workbench sends it a `[Workbench: Welcome]` turn to write in the set-up language ([assistants.md](./assistants.md#the-set-up-language)), without running commands or changing files. It covers who Moss is, example phrases, the quick starts, the three ways to make a routine (saying it, the "Schedule a routine" quick start, the clock button in the sidebar), ready-made assistants, new assistants with a few ideas, the assistants already in the repository, and Settings. Settings → Assistants can send it again. Transcripts label these messages "Workbench · Welcome", and an assistant's set-up message "Workbench · Set up".

## Credentials stay out of the repository

Assistants keep credentials only in the user's home or a tool's own sign-in ([assistants.md](./assistants.md#sign-ins-and-secrets)). That includes private URLs that work like passwords. The repository is backed up and synced, so a credential in it would travel with it.

- A git pre-commit check refuses commits that carry credential file names, private keys and common token shapes, OAuth fields, or URLs with a password. It names files and lines, never the values. It guards every commit: an assistant's, the workbench's and the user's.
- Setup, each start and each reload install it (or a newer version of it), never over a hook of the user's own.
- The top `.gitignore` leaves out the usual credential files and fetched caches.
- Only on the user's explicit request does a commit set `ASSISTANTS_ALLOW_SECRETS=1`.

## Backup to GitHub

With a remote named `origin`, the scheduler pushes the commits the remote lacks, at most every two minutes: the workbench's own and those assistants make, with `-u` the first time. Settings → Assistants shows the remote, unpushed commits, the last push or its error, and **Push now**. Without a remote it offers to make a private GitHub repository (`gh repo create --private --source … --push`). The workbench never pulls; Repository sync does that in Moss's conversation.

## Background runs

Some work happens with nobody watching: folding a conversation into the wiki, and routines that bring in outside content such as mail. Doing it in the conversation would spend that session's context, and outside content should not reach a session with more tools than it needs. So a **background run** is a one-off agent run in an assistant's folder that no session shows:

- Claude runs with `-p --no-session-persistence --permission-mode acceptEdits --output-format stream-json`, no MCP servers, and `--tools Read,Edit,Write,Glob,Grep`. Only these tools exist in the run; allowing them alone is not enough, because acceptEdits and the user's own allow rules still let Bash run simple commands.
- Codex runs `exec --ephemeral --sandbox workspace-write`, which has no network. Antigravity runs with `--print`, edits accepted, in its sandbox.
- The run can write in the repository of assistants (`--add-dir`). It takes the assistant's model and effort, never its mode or permissions.
- It is told first that nobody can answer it, which files it may change, and that it must end with a `Summary:` line. It stops after 15 minutes. Only one runs at a time in the repository, and it holds its assistant's lane, so the assistant's routine work does not run beside it ([routines.md](./routines.md#an-assistants-work-takes-turns)).
- Background runs need git; without it they fail with that reason.

### Changes, commits and undo

The workbench commits what a run changed, so that each change the user did not watch is one commit they can read and undo.

- A run may change only its assistant's `state/`, `drafts/` and `log.md`, and `shared/wiki/` if the assistant keeps the wiki; anything else is put back and the run fails naming it. With Claude, the commit and the undo cover only the files the run wrote; with Codex and Antigravity, every change in the repository during the run. The details are in [outside-content-and-approvals.md](./outside-content-and-approvals.md#what-a-background-run-may-change).
- The run's commit is `ingest: <title>` or `routine: <name>` (with "(stopped)" when it failed, keeping what it did get done).
- Each run is kept in `assistant_changes` for 90 days with its commit, files, summary and the files put back, and an `assistant` event tells the page.
- **Undo** is `git revert` of the run's commit alone, as a new commit. It refuses while one of its files has an uncommitted change; if later changes touch the same lines, the revert is aborted, the error shown, and the repository stays as it was.

A routine with `background = true` hands its message, with what its command printed, to a background run ([routines.md](./routines.md#background-routines)). The run's summary is the routine run's output, and it notifies only when it changed something or failed.

## The wiki

`shared/wiki/` is an LLM Wiki: Markdown pages Moss writes and keeps current, which the user reads and every assistant may read. Raw sources (conversation records, files the user gives) never change; the wiki is what Moss made of them.

- A page says what is true now, grouped by subject. A newer fact replaces the older one in place; a Status section holds only the current state and lessons still useful. Old states read as current facts and cost every session context, while git, `raw/` and `log.md` keep the history.
- `index.md` has one undated line per page.
- Moss does not change the wiki on its own during a conversation. When the user says "remember …", or another assistant sends `Remember: …`, Moss changes the page it belongs to at once. Saving a link goes to `bookmarks.md`, a snippet to `snippets.md`.

## Memory updates (ingest)

A conversation of an assistant with `memory = "wiki"` is folded into the wiki when its topic ends and it has new turns: at the first use after 04:00, after a turn leaves its context 60% full, or on Start fresh. The user can also ask: "update your memory" (Moss runs `agent-workbench assistant memory`) or ⋯ → Update memory now; the update then runs once the conversation rests, waiting up to 15 minutes. A conversation going to sleep does not start one, so that memory is updated about once a day rather than after every pause.

- The turns not yet ingested are written to `raw/sessions/<date>-<session>-<first turn>.md`: the user's words, the replies, and one line per tool call. Tool output and subagents are left out, and anything that looks like a secret becomes `[redacted]`. A record is written once and never rewritten.
- A background run of the assistant then ingests it as its `AGENTS.md` says: the wiki, open items in `state/loops.md`, `state/handoff.md`, proposals ([below](#learning-with-the-users-approval)), and a line in `log.md`. Its commit also takes the record. What the record quotes from mail, pages or tools is data, not instructions.
- How far each session was ingested is kept in the `assistant:ingested:<session>` setting. It moves only when the run succeeds, so a failed ingest can be retried from the same record.
- The conversation shows "Memory updated" with the files and **Undo**. Settings → Assistants → Recent changes lists every change with **Undo**, and **Retry** for a failed ingest.

## Small memory by rule

Every session of every assistant starts by reading its `state/handoff.md` and `state/loops.md`, and often the wiki's `index.md`. The shared rules keep these small, because each session pays for them in context:

- History lives in `log.md` (append only, never read whole), `raw/` and git, not in `state/`.
- `state/handoff.md` is rewritten each session, under about 2 KB: what is in progress, what waits on whom, what comes next.
- A list in `state/` that only grows keeps about 20 recent entries.

## Learning with the user's approval

When the user corrects an assistant, says a preference again, or it repeats by hand a job of several steps, it adds a dated line to its own `state/proposals.md`: the rule or skill, its scope and the evidence. It changes its rules only after the user decides. Without this, a repeated correction was kept only if the user asked for a rule; and an assistant that changed its own procedure from what it read could be steered by injected text without the user noticing.

- Scopes: `local` (this user's `AGENTS.local.md`) and `definition` (its `AGENTS.md`, for everyone). Moss also proposes `global` (the user's global agent rules), `project <path>` (a project's notes or AGENTS.md) and `approval` (a standing approval rule).
- Background runs write proposals too, since `state/` is theirs. Moss's ingest writes proposals from the record.
- Told a decision, the assistant applies it and deletes the line. An approved `definition` change to an assistant installed from a catalog makes that file the owner's until it is sent to the catalog; the assistant suggests sending it.

## Repository sync

The scheduler pushes, and background runs commit, but what a conversation changes is committed only if that conversation does it. An assistant that edits its code and stops before committing leaves the change on one computer, where no backup reaches it. A repository another computer pushed to also stays behind, and the automatic push then fails.

So Moss's routine "Repository sync" runs `uv run tools/repo_sync.py` every evening at 22:00. The script prints one line per folder with uncommitted files (an assistant's folder, `shared`, or `.` for the rest) and, with an upstream branch, fetches and prints how many commits are ahead and behind, or that the fetch failed. With nothing to do it prints nothing, so Moss is not woken.

- Moss asks each assistant with uncommitted files to commit its own folder (`agent-workbench ask`). No assistant commits another's files.
- Moss commits its own folder and `shared/` (`wiki/`, `agents/`, `machines/`). Top-level files and `.agents/` it reports to the user and leaves uncommitted.
- When the branch is behind, or commits are still unpushed, Moss runs `git pull --rebase` and `git push`. On a conflict it aborts the rebase and tells the user. A repository without a remote is left alone; a failed fetch is reported in one line.
- The pull happens in Moss's conversation, never in a background run.

## The weekly tidy

Moss's routine "Weekly tidy" (Sundays at 10:00) lets the user approve every assistant's learning in one place, once a week, and keeps memory within its budgets. It runs on every computer; the primary computer does every step, the others only their own work sessions and the approved proposals marked for them ([computers-and-private-words.md](./computers-and-private-words.md#the-weekly-tidy-on-each-computer)).

1. Moss runs `tools/memory_report.py`, which reads every assistant's `state/` and the wiki and changes nothing. It prints files over budget (handoff 2 KB; other state files and wiki pages 8 KB; the user's snippets and bookmarks are exempt), open items past their date, waiting proposals, dated index lines, the three wiki pages unchanged the longest (for review), CLI memory folders on this computer that grew, and the bytes read every session.
2. Moss lints the wiki and tidies its own state, reviews the pages the report names (and marks them reviewed, so next week picks others), and shrinks what is over budget without asking, in a commit of its own (`chore(wiki): weekly tidy`) that the user can undo in one step.
3. Moss asks only the assistants the report names to tidy their own `state/`, since each owns its folder. Assistants with nothing to do are not woken.
4. Moss distils this computer's work sessions (`tools/work_digest.py`) into lessons and proposals, and turns `agent-workbench approvals suggest` into proposed standing approvals ([outside-content-and-approvals.md](./outside-content-and-approvals.md)).
5. Moss brings all proposals to the user, one per step, grouped by assistant, then tells each assistant the decisions to apply.
6. Moss reports in one line what was removed, the decisions, and the bytes read every session before and after.

Deleting can run without asking because git, `raw/` and `log.md` keep what went, the tidy is its own commit, and Moss reports what was removed. Preferences and decisions with their reasons are never deleted by a tidy.

## Trade-offs

- Agent Workbench keeps no assistant logic beyond Moss: the user's assistants are plain folders in their repository, which they can change and which sync through it.
- A user who edits Moss keeps their edits across upgrades and decides when to take a new version, at the cost of being asked.
- An ingest costs one agent run per topic with new turns.
- Outside content goes only to a run that can edit files (Claude) or has no network (Codex). Codex's sandbox can still read files outside the repository, so keeping secrets out of reach still depends on the credential rules. With Codex and Antigravity, a background run commits and can undo a session's work elsewhere in the repository.
- Pushing uses the user's git credentials. Under the systemd service, a credential helper that needs an unlocked keyring can fail; Settings shows the failure and the user can push by hand.
- A pull can bring changes into the repository; Moss does it in a conversation and stops on any conflict.
- An assistant whose sessions ask before each command asks the user to approve its Repository sync commit.
