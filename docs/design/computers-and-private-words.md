# Computers and private words

How one repository of assistants works on several computers, how the user's global agent rules reach every agent session, and how the user's private words are kept out of public repositories.

## One repository on several computers

The repository of assistants is a git repository that its owner may clone on several computers, each running Agent Workbench. Each computer pushes its commits ([moss-and-memory.md](./moss-and-memory.md#backup-to-github)) and Moss's Repository sync pulls the others' ([moss-and-memory.md](./moss-and-memory.md#repository-sync)). Everything that must agree across computers (routines, rules, approvals) lives in the repository; what holds on one computer only has a page of its own.

## Routines on chosen computers

Every computer runs every routine by default. A routine that sends, posts or reminds (a mail check, a daily report, a reply to comments) would then run once per computer, and its sessions would write the same `state/` files on each.

- A routine in `assistant.toml`, or its entry in the owner's `settings.toml` (`[routines."<name>"]`), may list `computers = ["<host>", …]`.
- A computer whose host name is not in the list does not schedule the routine, and drops it if it had. Names compare without case and without a domain.
- No list: every computer.
- The list lives in the repository, so every computer agrees. Standing approval rules take the same `computers` list ([outside-content-and-approvals.md](./outside-content-and-approvals.md)).

A routine that sends, posts or reminds runs on one computer. Repository sync and the weekly tidy run on every one.

## A page per computer

What holds only on one computer (paths, installed tools, a device) would be read as true by the other computers if it were in a rule, the wiki or a CLI's memory. So `shared/machines/<hostname>.md` holds what is true only on that computer, and `Primary: yes` on exactly one. The shared rules tell every assistant to read such facts there when a step depends on the computer, and to write them there, not in `AGENTS.local.md`, the wiki or `state/`.

## A new computer

On a new computer the user sets up (Moss only) and asks Moss to use their repository. After the user approves, `agent-workbench assistant clone <address>` makes that repository this computer's in place: the folder stays where it is, so Moss's conversation carries on, and what was there is kept on a local branch `before-clone-<time>`, never pushed. Installed assistants' definitions come back from their catalogs at once, every assistant is listed, and its routines start. An empty remote gets this repository instead, as a backup. An address with a token or password in it is refused; a private repository uses git's sign-in. Only Moss or the user in a terminal runs it, since its assistants' routines start at once.

Moss then, asking one step at a time:

- makes this computer's page;
- adds the private-words push hook to every clone of a public repository the user names ([below](#where-private-words-are-checked));
- asks whether this is the primary computer;
- asks, for each routine that sends, posts or reminds, where it runs, and writes `computers` in that assistant's `settings.toml`;
- offers to give every agent session the global rules ([below](#the-global-agent-rules)).

## The global agent rules

Rules every agent session should follow (the user's habits, and how a work session reaches the assistants) would otherwise live in one computer's home folder, outside any repository: not backed up, not on the other computers, and kept tidy by nobody.

- `shared/agents/AGENTS.md` in the repository holds them. Agent Workbench writes it when it is missing: a short header, an empty "Your rules" section, and a block between `<!-- agent-workbench:begin … -->` and `<!-- agent-workbench:end -->`.
- The block is the workbench's. It tells any agent session how to ask the assistants (`agent-workbench ask main …`, with `--wait` in a terminal), to hand lasting lessons to Moss (`tell main "Remember: …"`), and how a project records decisions. Each version replaces only that block; a file without the block is left alone. `moss export` carries the block back, never the user's rules.
- The rest is the user's. Moss keeps it and changes it only with the user's approval (proposals with scope `global`). In the weekly tidy Moss proposes removing rules a project's own AGENTS.md already says, that a tool now does by itself, or that hold on one computer only (those move to its page).
- Every agent session gets the rules as a copy, not a link: at each start and reload, Agent Workbench writes them between `<!-- assistants:global-rules:begin … -->` and `<!-- assistants:global-rules:end -->` in `~/.agents/AGENTS.md`, writing through a link if that file is one. Codex's `~/.codex/AGENTS.md` may link there; Claude Code imports it from `~/.claude/CLAUDE.md`. A copy is used because other programs that write that file then change only their own part, never the repository, and because Codex reads no imports.
- Only a file that already has the markers gets the copy, so a home folder is never changed unasked. Moss adds the markers on each computer after asking, and offers rules already in that file that hold for every computer as proposals.

## The weekly tidy on each computer

Moss's weekly tidy ([moss-and-memory.md](./moss-and-memory.md#the-weekly-tidy)) runs on every computer, because each computer has its own work sessions and CLI memory.

- Each computer distils its own work sessions: `tools/work_digest.py` reads the Claude Code and Codex records of the last seven days outside the repository and prints only what the user typed and each session's last reply, cut to a fixed budget. Moss turns what lasts (corrections, preferences said again, things that went wrong twice) into wiki lessons and proposals, citing the session; the digest itself is never copied. The digest also names projects worked on whose `docs/adr/` still holds landed records, for Moss to propose converting them into design pages.
- The memory report names this computer's CLI memory folders that grew; Moss proposes moving lasting decisions into the project's docs and deleting finished progress, and changes them only after approval.
- The primary computer also tidies the wiki and the other assistants, and asks the user about all proposals. The others do only their own work sessions and the approved proposals marked for them.
- A decision that must be applied on another computer (its CLI memory, a file only there) waits in the proposals file as `- [a] … (approved; computer: <hostname>)`. That computer's tidy applies it and deletes the line.

## Private words

Moss's definition, the shared rules and catalogs' assistants are published for everyone, but they are changed from inside one user's repository: Moss improves its own procedure, an assistant gets a fix while in use, and `moss export` or a push carries the result to a public repository. A rule that nothing about the user goes in a definition is not enough on its own, so the user's private words are listed and checked where text leaves the computer.

- `shared/private-terms.txt` lists them, one per line (`#` starts a comment): employer, own projects, channel, personal tools and habits, names. Moss keeps it and adds a word when the user tells it something that must stay out of public repositories.
- Without being listed, the computers' names (the pages in `shared/machines/`), the home folder's path and the repository's git e-mail count too.
- Words that start or end with a Latin letter or digit match as whole words, without case; other scripts match anywhere.
- A preference or choice of the user's goes in that assistant's `AGENTS.local.md` (or the top one, for all assistants). A definition states the default and says how a user changes it. Dated decisions and "the user chose" phrasing do not belong in a definition.

## Where private words are checked

- **`moss export`** stops at a definition file holding one of the words, naming the file and the word, as it does for a credential; nothing more is copied.
- **`shared/tools/private_check.py`** (part of Moss's definition) checks files (`scan`), the lines added in a range of commits and their messages (`diff`), and, as a git `pre-push` hook, every commit a push would send that no remote has. `private_check.py install <clone>` adds the hook.
- Moss adds the hook to each clone of a public repository on each computer, and lists those clones on the computer's page. A clone's own pre-push hook is never replaced; the command says how to add the check to it.
- A hit prints the file, line and word, and nothing is pushed. The hook says to move the text to the user's own files, or, if the word is not private, to remove it from the list. Moss never weakens a check or bypasses it to get something out.
- A standing approval never lets a push to such a clone through ([outside-content-and-approvals.md](./outside-content-and-approvals.md)).

Credentials are a separate check: the pre-commit check of the repository of assistants ([moss-and-memory.md](./moss-and-memory.md#credentials-stay-out-of-the-repository)).

## Trade-offs

- An older Agent Workbench rejects `computers` as an unknown setting, so every computer should be updated before a routine names one.
- Two computers can change the wiki in the same week; Repository sync rebases and stops on a conflict.
- The global rules are versioned and backed up with the repository and follow the user to every computer. A change reaches a computer's sessions at its next start or reload. What another program adds to `~/.agents/AGENTS.md` stays on that computer; Moss can offer it as a proposal.
- The work digest reads session records only on the computer that has them and keeps nothing; the wiki gets lessons, never the records.
- Leaks are stopped where text leaves the user's computer, whoever wrote it. The list itself is private data and lives only in the private repository; a computer without it checks only computer names, the home folder and the e-mail.
- A word that is also common (a product name, a tool everyone uses) can block a legitimate change. `git push --no-verify` bypasses the hook.
- Nothing in the workbench itself checks a catalog's definitions for private words; a catalog clone is covered once it has the hook.
