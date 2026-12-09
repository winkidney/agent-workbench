# Assistants

What an assistant is and how the workbench sets it up, shows it, configures it and installs it from a catalog: the folder and its files, topics, the card and its languages, settings and session options, icons, how assistants ask the user, separate sessions on request, and the line between an assistant's definition and its owner's data.

## An assistant is a folder

Some work is done the same way every time, and people want one assistant that knows them and carries on from day to day. Each such job has its own procedure, scripts and schedule, which must be easy to keep and change. The CLIs already have most of what this needs: Claude Code and Codex read instruction files from the session's folder and the folders above it, and find skills next to them. A plugin system inside the workbench would duplicate this and be harder to keep, so an assistant is plain files.

- **One repository of assistants.** Each folder one level under its root with an `assistant.toml` is one assistant. The folder holds its procedure (`AGENTS.md`), skills (`.agents/skills/`), scripts (`tools/`), what is in progress (`state/loops.md`, `state/handoff.md`) and what it did (`log.md`). Everything is in git, so it is reviewed, changed and undone like code, and the assistant can change its own procedure when asked.
- **One procedure for every agent.** `CLAUDE.md` imports `AGENTS.md`, and `.claude/skills` links to `.agents/skills`, so Claude Code and Codex read the same procedure and skills. Where links cannot be made (Windows without the right), a note says to copy the folder.
- **Shared files at the top.** The repository's top holds the rules every assistant follows (`AGENTS.md`), shared skills (`.agents/skills/`: `create-assistant`, `help`, `start-session`), shared tools (`shared/tools/secret.py`) and the shared wiki (`shared/wiki/`). Every assistant reads the wiki; only one with `memory = "wiki"` (the personal assistant) changes it. Each assistant owns its folder and reads, but does not change, another's.
- **The workbench reads only `assistant.toml` and `settings.toml`.** The procedure is the CLIs' business, so the workbench has no assistant logic to keep in step with them. Unknown keys are errors, so a typo does not pass silently. A file with an error is listed with it, and its routines stay as they were until it is fixed.
- **Agents.** An assistant runs on Claude Code, Codex or Antigravity (`claude`, `codex`, `agy`). Each assistant has its own agent, so assistants on different agents work side by side.

## What assistant.toml holds

Top-level keys:

- `name`, `agent`, and `agents` (the agents its author made it for; left out means all).
- `sessions`: `per-task` (the default) or `continuous` (see Topics).
- `memory`: `state` (the default; it keeps `state/` and `log.md`) or `wiki` (it also keeps the shared wiki).
- `enabled`: `false` turns it off.
- `ready`: `false` until its setup is done. A file without it counts as set up, so older assistants are not asked to set up again.
- `icon`: a built-in drawing or a `.png` in its folder.
- The card: `description` (one line), `capabilities` and `examples` (lists), `requires` (what it needs from the user), and `[translations."<lang>"]`.
- `[options.<agent>]`: its sessions' model, effort, mode and permissions.
- `[[routines]]`: its routines.
- `outward`: what it runs that sends, posts or pays, which a standing approval never allows.

Limits keep the card readable: `description` and every list item are one line of at most 200 characters, and each list has at most 12 items. A name is one line of at most 60 characters.

## Definition and the owner's data

An assistant's definition is what its author would share; everything else in its folder is its owner's. Keeping them apart lets an assistant be shared, installed and updated without carrying anyone's data, and lets an update replace the definition cleanly.

- **Definition files** (`definitionFile`, `defs.go`): `assistant.toml`, `AGENTS.md`, `config.example.toml`, `icon.png`, `.gitignore`, `.claude/settings.json`, `tools/`, `.agents/` and `examples/`.
- **The owner's files:** `settings.toml`, `config.toml`, `state/`, `log.md`, `AGENTS.local.md` and any folder of records. Caches (`__pycache__`, `.pyc`) are neither.
- **Made where it is installed, never distributed:** `CLAUDE.md`, `.claude/skills` and `AGENTS.override.md`.
- **`settings.toml` takes precedence over `assistant.toml`.** It holds the owner's choices: display name, agent, topics, on or off, `ready`, icon, session options, card text (`description`, `capabilities`, `examples`, `requires`) and routines by name. The page and the assistants write there; `assistant.toml` stays the author's. An older procedure that still edits `assistant.toml` works, and that edit counts as the owner's change.
- **Routines in `settings.toml`.** `[routines."<name>"]` changes only the keys it sets of the author's routine of that name; a new time replaces the author's time rather than adding to it. Another name is a routine of the owner's own, which needs a time and a message or a command. A change to a routine the author has since removed is ignored, so an update never breaks the assistant; the update says so.
- **The owner's rules in `AGENTS.local.md`.** Their rules and who they are go beside `AGENTS.md`, never in it, and both agents read it after `AGENTS.md`: Claude through `CLAUDE.md` importing both, Codex through `AGENTS.override.md`, which Codex reads in place of `AGENTS.md`. The workbench makes `AGENTS.override.md` from the two before every session and background run, at start, and after installs and updates. It is excluded from git and always the workbench's, because one written by anyone else would replace `AGENTS.md` for Codex. This works in every folder with an `AGENTS.md`, the repository's top and the personal assistant's folder included.
- **Card edits from the page.** For an assistant installed from a catalog, and for any card that has translations, the page writes card text to `settings.toml`, so the author's English and translations stay as written. For other assistants the page writes the card to the top of `assistant.toml`. Every other choice the page makes goes to `settings.toml`.

## Topics

- **Per task.** A `per-task` assistant starts a new session for every request and every routine run.
- **Continuous.** A `continuous` assistant keeps one ongoing session. A new one starts with the first use after 04:00 the next day, after a turn leaves the context 60% full, or with **Start fresh** (⋯ menu), and only while the session rests (not working, not waiting for the user). A note above the composer suggests starting fresh once the conversation passes 40% of its context.
- **What carries over is in the files.** A new topic forgets the conversation, not the work: `state/handoff.md` and the wiki carry over, and the procedure says to read them first. So the procedure must write down what matters.
- **Switching agent or topics starts a new topic** for a continuous assistant, because its ongoing session belongs to the old agent or mode. The files are kept.
- The workbench keeps each continuous assistant's ongoing session and its earlier ones (the newest 50).

## Setting up the repository

Assistants are offered where they are used and set up only on confirmation, so that people find them without anything popping up.

- **Offered in the sidebar.** Until assistants are set up, the sidebar's Assistants section shows one row, "Moss · Set up". That row, **Set up…** in Settings → Assistants and "Set up assistants…" in the routine dialog open one dialog. It says what setting up makes and asks for the personal assistant's name, its agent and the language, with the folder under a disclosure.
- **Defaults.** The folder is `~/assistants`; the name is Moss; the agent is Claude Code if installed, else Codex, else Antigravity (`defaultAgent`, also in `GET /api/assistants`). With none installed, setup says so. Empty fields take the defaults.
- **Setting up writes only what is missing.** It runs `git init` when git is there, writes the shared files the repository lacks, and makes the personal assistant (`main`) only when the repository has no assistant yet. It never overwrites a file. A new repository's first commit holds everything; an existing one (a clone from another computer) gets only what setting up wrote.
- **The personal assistant** is a continuous assistant with `memory = "wiki"`. It is named Moss unless the user names it otherwise; its procedure says its name is the `name` it is given, so a rename needs no other edit. Its procedure and the shared rules come with Agent Workbench, not from a catalog. It cannot be turned off and is always listed first.
- **Older repositories catch up.** At start and on reload, the workbench writes the shared files a repository lacks (such as a new shared skill) and commits them as "chore: add shared files from Agent Workbench". It never changes a file that is there.
- **Confirming opens Moss**, whose first turn is a welcome written in the chosen language.

## The set-up language

Assistants write to the user in one language: English, 简体中文 or 繁體中文.

- **Preselected from the user's locale.** The page preselects the browser's language: `zh-TW`, `zh-HK`, `zh-MO` and Hant scripts give 繁體中文, other Chinese 简体中文, anything else English. Setting up from the command line uses the computer's locale. Setting up a clone of an existing repository keeps the language its rules name.
- **Kept in two places.** The `assistants` setting holds it, and a rule line in the root `AGENTS.md` names it for the agents. Settings → Assistants changes both and commits the rule.
- **A saved choice is never changed.** Repositories set up before the language was saved keep 简体中文, as they had.

## Making new assistants

- **Moss looks in the catalogs first.** When the user wants an assistant, the create-assistant skill lists the catalogs' assistants and offers up to three that fit. Only when none fits does Moss make a new one.
- **Moss makes one by skill.** The create-assistant skill tells the agent to find out the job, propose the assistant (name, folder, agent, topics, card, procedure, scripts, routines, the steps needing approval, the icon) and wait for the user's approval, then create it with `agent-workbench assistant new` (`POST /api/local/assistants`), write its procedure and scripts, and commit. The skill also holds the conventions: the layout, the sections of `AGENTS.md`, scripts run with `uv run` with a test each, routines that start switched off, secrets only in the user's home. An agent only adds folders, after the user approved the plan, and the result can be undone like any commit.
- **New assistant in Settings** asks for a name, a folder, the agent and the topics. The assistant starts with a `[Workbench: Set up]` message asking the user what it is for.
- **One template.** Every assistant starts from the same template (`assistant/each`); the personal assistant from its main part. Every assistant but `main` gets a `.gitignore` for `raw/` (fetched data and scripts' bookkeeping). `assistant new` never replaces a folder.

## Setting up an assistant

- **`ready` drives the offer.** A new or installed assistant has `ready = false`. Its card says "Not set up yet" with **Set up** (`POST /api/assistants/{dir}/setup`, which sends `[Workbench: Set up]`), its sidebar row says "set up", and its menu offers **Set up…**.
- **The set-up conversation** asks for what the assistant needs, one step at a time, fills in its card, switches on the routines that work in `settings.toml`, and sets `ready = true` there.
- **`requires`** lists what an assistant needs from the user, each item with the ways it can be given (a signed-in CLI, an MCP server, an API token, an account). The card shows it under **What it needs**.

## Asking the user

Assistants that asked in plain text left a question at the end of a long answer, or several at once, and the user had to find it, type the answer and keep track of what was still missing. So every request for information comes the same way, as a step-by-step wizard. The shared rules (`internal/workbench/assistant/root/AGENTS.md`, shipped to every repository) say:

- **Through the client's question tool.** Whenever an assistant needs a choice, a fact, a name or a confirmation, in setup or any other task, it asks with AskUserQuestion in Claude (2–4 options, the recommended one first; the user can always type their own answer), or a short numbered list in Codex. Not as an open question at the end of its text.
- **One question per step.** When several things are needed, it says which step this is ("2 of 4"), asks one, acts on the answer, then asks the next. It does the configuring itself with scripts.
- **Steps done outside the conversation are confirmed the same way**, with a question such as "Done" / "Ran into a problem", after which the assistant checks.
- **Approval is part of the procedure, not of the workbench.** Before a step its procedure marks for approval, Claude asks with AskUserQuestion (Approve, Change, Reject), which shows as a card, marks the session as needing the user and notifies. Codex ends its turn with a line starting `Needs your approval:`. Work with no such step is done to the end.

## Sign-ins and secrets

Secrets never pass through the conversation or the repository.

- **Done by the user outside the conversation.** The assistant says what it needs and why, then gives one thing to do: `uv run ../shared/tools/secret.py set <name>` (hidden input, saved with mode 600), the tool's own login (`gh auth login`, `uv run tools/<x>.py auth`) that opens the page and records the result, or `secret.py open <url>` for a sign-in page. It checks with `secret.py check`, which never prints a value. It never asks for, repeats or stores a secret, code or callback URL; secrets are never asked through the question tool.
- **Stored only in the user's home.** Scripts read credentials at run time from `~/.config/assistant/secrets/`, or use a tool's existing sign-in. `config.toml` names the file, never the value. Claude Code is denied reading that folder (`.claude/settings.json`); Codex's sandbox does not restrict reading, so that denial is a second line, not the guarantee.

## The home card

Opening an assistant used to show only a name and an empty box. The card says what the assistant does, how to ask it and whether it is set up, from plain fields the user or the assistant can change.

- **What it shows** (`web/src/assistants/AssistantHome.tsx`): name, icon, agent, topic mode and on/off; the description and what it can do; requests to try, which fill the composer; what it needs; its routines and their state; what waits for the user and what runs now; "Not set up yet" with **Set up**; Settings and its procedure.
- **Where.** It is shown above a new request, and from an ⓘ button in the assistant's conversations.
- **Kept true by the assistant.** The shared rules ask each assistant to keep its card true when its procedure changes; card text the user wants different goes in `settings.toml`.
- **Moss's quick starts.** Above Moss's empty composer, a row of starts: the requests to try on its card, then **Install an assistant** and **Schedule a routine**. One fills in the start of a message or opens the routine dialog; nothing is sent. The shared `help` skill tells the assistant what to offer and to ask for what a half sentence leaves out. Moss's card also has **Browse assistants**, which opens the catalog.

## Card languages

An author writes a card once, but its readers set up in different languages. So the base card is English, and translations are optional.

- **English base.** `name`, `description`, `capabilities` and `examples` at the top of `assistant.toml` are English.
- **Translation tables.** `[translations."zh-Hans"]` and `[translations."zh-Hant"]` hold any of the same four keys. The card is shown in the set-up language, each field from the translation where it has one and from the English otherwise. The catalog's list shows its entries the same way. Another language's table is refused, and a translated field has the same limits as the English one; the English card is checked whatever language is shown.
- **The owner's text still wins** in every language: card text in `settings.toml` replaces the author's.
- **Changing the language reloads the cards.**
- **Moss's card** is written by the workbench into its `assistant.toml` in the set-up language, with no translations. A later version replaces it only while it still says what an earlier version wrote.
- **New assistants.** The create-assistant skill writes the base card in English, and a translation in the user's language when it is not English.

## Settings

Each assistant's choices are made in the page and kept in its `settings.toml`.

- **Its Settings dialog** (`web/src/assistants/AssistantSettings.tsx`, from the card, its ⋯ menu or Settings → Assistants): name, description, capabilities, examples, what it needs, agent, topics, on/off, icon and session options; its routines, with switches and Run now; its files, which open in the preview panel.
- **The sidebar's ⋯ menu:** Open, Settings…, Set up… while not set up, the agent (an agent not installed is disabled; `installed` in `GET /api/assistants`), Start fresh, New routine for it, Move up / Move down, and Turn off.
- **Saving** sends `PATCH /api/assistants/{dir}` with only what changed (`PatchAssistant`). The result is checked before it replaces the files, so a change never breaks them, and then committed.
- **On and off.** A turned-off assistant is listed under Show more, its routines wait (a once routine records why it skipped), and messages to it are refused. Moss cannot be turned off.
- **Order.** Moss is always first; the order the user drags the others into (by pointer, a long press on touch, or Move up/down) is kept in the `assistants` setting.

## Session options

Every assistant session once started with Settings → Agents' defaults, so a personal assistant, a code reviewer and a mail sorter all ran with the same model and effort. Each assistant now has its own.

- **A table per agent:** `[options.claude]`, `[options.codex]`, `[options.agy]`, each with optional `model`, `effort`, `mode` and `permissions`. Switching the agent keeps every table. The values are each CLI's own and are not checked against its list: a model a CLI does not know fails when the session starts, as it would in the page.
- **Layers.** A session an assistant starts takes the request's own choice, over the assistant's table for its agent, over Settings → Agents. This covers requests, routines, `assistant send`, the welcome, the set-up conversation and new topics. A message that joins the ongoing topic keeps that session's settings; the composer changes them there.
- **The request screen shows the pills**, starting from the assistant's settings (`GET /api/assistants/{dir}/options`), and sends them with the message. **Save as <name>'s default** keeps the changed ones.
- **The Settings dialog** shows the pills for the agent picked there; "Default" leaves a setting to Settings → Agents. Saving sends `options: {<agent>: {…}}`, which replaces that agent's table: the owner's table in `settings.toml` replaces the author's whole.
- **The assistant can change its own options** (in `settings.toml`, then `assistant reload`), only when the user asks.
- **Background runs take only the model and effort.** Their limits never loosen with the assistant's mode or permissions: Claude keeps only the file tools, Codex the workspace sandbox.
- Speed stays a per-session choice.

## Icons

A list of assistants drawn alike was told apart only by name, and the agent could be read only from a drawing an uploaded picture would not have. So each assistant has an icon, and the agent is a badge on any icon.

- **Twelve built-in drawings**, by what an assistant does: `camera` (the default), `mail`, `review`, `video`, `calendar`, `bell`, `globe`, `chart`, `book`, `chat`, `doc` and `toolbox`. Each is pixel art at 16×16 (the sidebar; ink within the middle 14×14 like its other icons) and 32×32 (larger sizes, scaled by whole multiples), in the workbench's greys with one accent (`web/src/components/assistantIcons.ts`).
- **The agent badge** sits in the bottom-right corner, ringed in the background colour: the agent's own mark in a small tile from 48 pixels up (the card), a dot in the agent's colour below (the sidebar, the conversation's title).
- **`icon`** names a drawing, or a `.png` in the assistant's folder: a plain file name, no path. Anything else makes the file invalid. A named file that is missing shows the camera; no `icon` shows the camera.
- **Uploading.** The page cuts the picture to the square in its middle and scales it to 128×128 PNG. The server takes only a 128×128 PNG of at most 512 KB, saves it as `icon.png` in the folder and sets `icon = "icon.png"` in `settings.toml`, committed together, so the icon travels with the repository. It serves the file only as `image/png` with `nosniff`, at an address that changes with the file's time, so browsers may keep it. Removing the upload deletes the file and goes back to the camera.
- **A new assistant** picks the drawing closest to its job; the create-assistant skill names them. A new drawing needs both grids, its name in `builtinIcons` (Go) and in the skill's list.

## In the sidebar

- Assistants are listed above Pinned, with the state of their latest session; one unfolds to its sessions.
- An assistant's sessions are listed only under it, not under Projects or Active. Its row and the section carry its state and the needs-you badge.
- The highlighted row is the assistant open now, whether its new request or one of its sessions.
- A clock button in the sidebar's header opens the routine dialog aimed at Moss.

## Reloading

`assistant.toml` and `settings.toml` are read at start and again only when something says they changed, rather than checking every file on every scheduler wake and API call:

- a page load or refresh (`POST /api/assistants/reload`);
- a change made in the page;
- `assistant new`, `assistant install`, or `assistant reload`, which assistants run after editing their own files;
- **Reload assistants** in Moss's menu or in Settings → Assistants.

A reload also writes missing shared files and brings back, from their catalogs, definitions that installed assistants are missing. Scripts run as fresh processes each time, so nothing needs a restart.

## Starting a separate session

Sometimes the user wants a piece of work done in a session of its own ("start a new session in my-app to fix the login bug"), listed under its project and continued there like any other, not inside the assistant's conversation.

- **One command.** `agent-workbench session new [--folder DIR] [--agent claude|codex|agy] [--title T] "first message"` starts an ordinary session in the folder with the user's settings for new sessions, and sends the message. The folder defaults to the current directory and the agent to the asking session's. It goes through `/api/local/sessions` like the other agents' commands, and prints the new session's title, folder and id.
- **Only an assistant, only when asked.** The workbench accepts it only from a session in an assistant's folder, not from a terminal or a project session. The `start-session` skill tells assistants to use it only when the user asks, never on their own, and not for their own sub-tasks (their CLI's subagents are for those).
- **Labelled, then left to the user.** The first message starts with `[From another session: <assistant>: <title>]`. The new session is a root session in its project, not a subagent and not one of the assistant's sessions. The assistant does not follow it; the user continues it. Like any session it can still be reached with the agents' `ask` and `tell`.

## Catalogs

Sharing an assistant once meant copying its folder and taking the owner's data out by hand, and whoever took a copy never got the author's later changes. Catalogs keep the definition with its author and the data with its owner.

- **A catalog is a git repository of assistants:** each top-level folder with an `assistant.toml`. A default catalog is offered (`DefaultCatalog`, `catalog.go`); the user can add others. The workbench keeps a clone of each in its data directory.
- **Installing.** **Add from a catalog** (Settings → Assistants) lists the catalogs' assistants, with the agents each works with, and installs one into a folder: its definition files, then `config.toml` from `config.example.toml`, empty state and log, the chosen agent in `settings.toml` when it is not the author's, and a commit. An agent the author did not list in `agents` is refused. Its routines stay off until it is set up (catalog authors write them with `enabled = false`). The page says that its scripts will run on this computer, and, for Codex, when its Claude settings deny it tools that no Codex sandbox option replaces.
- **The lock.** `assistants.lock.toml` records each installed assistant's catalog, folder there, commit, and the digest of each definition file. A definition file whose content matches is listed in `.git/info/exclude` (not committed, and taken out of the index if it was); a file the owner changed is committed as theirs. This is refreshed on every commit the workbench makes and at start. So the owner's repository holds only their data, choices and changes, plus the lock.
- **Another computer.** A clone of the repository gets the missing definitions back from the catalogs at the locked commits, at start, on reload and when assistants are set up there. An assistant whose catalog cannot be reached says so.
- **Updates.** A minute after start and then once a day, and on request, the workbench fetches each catalog an assistant was installed from and says what a newer commit would do, file by file, with what runs on this computer (scripts, Claude's settings, a routine's command) shown apart, and what the owner's `settings.toml` keeps over it. Nothing updates without the owner's word. A file the owner did not change takes the catalog's version. One they changed gets the catalog's change merged in (`git merge-file`, with the locked version as the base) and stays theirs. A file deleted in the catalog is deleted here unless changed here. What does not merge (a binary file such as an icon always) is kept as theirs unless they choose the catalog's, and both catalog versions are saved in the data directory for merging by hand or by Moss. The lock then names the new commit, the base of the next update.
- **Uninstalling** is deleting the assistant's folder.
- **Background runs cannot change definition files:** what a run changes of them is put back from a copy taken before it.
- **Binding an older repository.** "Bind my existing assistants to this catalog" first shows, per assistant the catalog also has, which files match (they leave the repository), which differ (kept as the owner's), which are added, and which settings move out of `assistant.toml` into `settings.toml`. `assistant.toml` becomes the catalog's only when what differs is the owner's settings. A file can be taken from the catalog instead of kept. It leaves out an assistant whose folder has uncommitted changes (others' work in progress does not hold it up), and leaves Moss alone.
- **Moss installs and updates too.** `agent-workbench assistant catalog`, `assistant install` and `assistant update [--check]` reach the same functions through the local commands' API (this computer, the agent token).
- **Setup steps in catalogs** write `settings.toml` and `AGENTS.local.md`, never the definition, so an update stays a replacement.

## What the workbench commits

The workbench commits what it changed and nothing else. Its commits (shared files, settings, icons, the language, an install, an update, a binding) go through a temporary index with only their own paths, and the definition files leaving the index; an assistant's work in progress elsewhere stays uncommitted. Only setting up a new repository and a backup to GitHub commit everything.

## Trade-offs

- **A new topic forgets the conversation.** Only what the procedure wrote down carries over, so the procedure must write it down.
- **Switching an assistant's agent costs its ongoing conversation**, not its files.
- **Codex approves and asks in prose.** It has no question tool in its Default mode, so its numbered lists and `Needs your approval:` line are a convention the rules ask for, not something the page shows as a card.
- **A wizard takes more turns** than one message asking for several facts at once.
- **The secrets folder is protected for Claude only.** Codex's sandbox does not restrict reading, so the denial is a second line.
- **Installing runs someone else's scripts.** Routines stay off until set up and the page says so, but nothing verifies a catalog's author beyond its git address.
- **Model names are not checked** against each CLI's list; a wrong one fails when the session starts.
- **An agent can start sessions and make assistants.** An agent tricked by outside content could start a session with a message, as it could message an assistant; it still runs only with the user's own settings and approvals. Making an assistant only adds a folder after the user approved the plan, and can be undone.
- **Assistants made before cards have none.** Their card says so and offers Settings.
