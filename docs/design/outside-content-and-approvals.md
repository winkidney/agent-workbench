# Outside content and approvals

How the workbench keeps outside content away from agents until the user approves, what a background run may change, and the standing approvals the user writes so that what they authorized once goes through by itself.

## Outside content waits for the user

Outside content (new mail, a fetched page) can be written to steer the agent that reads it. An agent steered so, with write access to the repository of assistants, could change a script a routine runs later (which may have the network and a password), add a command routine to an `assistant.toml`, rewrite another assistant's `AGENTS.md`, or put instructions into the shared wiki that every later conversation reads. So the workbench, not an agent, shows the user what came in, and an agent sees it only after the user approves.

- A routine with `approve = true` holds what its command printed; nothing reaches an agent until the user approves. Its `preview` file shows the user what came in (a mail's sender and subject) on the assistant's card, read by the workbench and rendered without HTML or live links. See [Approval and the preview](routines.md#approval-and-the-preview).
- A script that fetches outside content prints only what the agent needs to find it (how many mails, their files), not the content itself, so that subjects do not reach the agent in the routine's message, outside the files that mark them as data. The mail assistant puts senders and subjects into the preview, escaped so that a subject cannot become a link, an image or HTML, and keeps each mail's headers and body in a code block in its own file.
- Approving still hands the content to an agent, and what it says can still steer that run. It is now a run the user started, and one that cannot change scripts, settings or procedures (see [What a background run may change](#what-a-background-run-may-change)).
- A routine rule can let a run go on without the user, but only when the assistant's own script says so (see [Routine rules](#routine-rules)).

## What a background run may change

A background run (an assistant's routine or memory update that no session shows) may change only its own files: its assistant's `state/`, `drafts/` and `log.md`, and `shared/wiki/` if the assistant keeps the wiki (`memory = "wiki"`). Its procedure, settings, skills and scripts are not among them, so that text the run read cannot change what runs later or what the next session is told. The preamble every background run is given says so.

Every other change is put back after the run, before the commit. The change and its routine run then fail with the files that were put back (`blocked`), so that the user hears about it.

With Claude, the workbench knows what the run wrote: Claude runs with `--output-format stream-json`, and the file each Edit and Write call names is the run's. So the commit and the undo cover only those files, and the work of a session or another assistant in the repository meanwhile is neither committed in the run's name nor undone:

- Before the run, only the places it may write are committed on their own ("chore: keep changes made before …"). Changes elsewhere stay uncommitted and untouched.
- After the run, the files it wrote that it may change are committed alone (`git commit -- <paths>`). An ingest's commit also takes the record it read.
- A file it wrote outside its places is put back as it was before the run: the user's uncommitted edit if there was one, otherwise the last commit. Files git ignores (an assistant's `config.toml`) are copied before the run, the smallest first within 16 MB, and put back with their permissions. A file the run made is removed; one that existed but was too large to copy is left as the run wrote it and named in the run's error, never removed.
- **Undo** reverts the run's commit alone, and refuses while one of its files has an uncommitted change. If later changes touch the same lines, the revert is aborted and the repository stays as it was.
- Other commits of the whole repository (setting up, a new assistant, the language, backing up, **Always allow this**) wait for the background run in progress.

Codex and Antigravity do not report what they write (Codex's sandbox can write with any command). For them the whole repository is committed before the run, every change during the run counts as the run's, and every change outside its places is undone: a changed or deleted file is restored from the last commit, a new file is removed.

For every agent, the agent files (`CLAUDE.md`, `AGENTS.override.md`, which may be excluded from git) and the definition files of assistants installed from a catalog (not tracked in the user's repository) are copied before the run and put back after it, since one would steer every later session.

## Commands and background runs take turns

A command from an assistant's routine waits while a background run changes the repository, and the other way round. So a file a run changed is put back before any command can run it.

## Standing approvals

Sessions start with the agents' own automatic approvals (Claude's auto mode, Codex's auto review). What those leave for the user still waits for the user, every time: the same `git push` in the same repository, the same mail check. Standing approvals let what the user authorized once go through by itself, with a record.

- `shared/approvals.toml` in the repository of assistants holds `[[rule]]` tables. It follows the repository to every computer; a rule with `computers = [...]` holds only on those computers (host names, compared without case or domain).
- Rules only allow. What no rule matches waits for the user as before, and some requests no rule can allow (see [What no rule can allow](#what-no-rule-can-allow)).
- The file is read again when it changes. A file that does not parse, has an unknown setting or a rule that does not check allows nothing; the workbench says why in its log.
- A rule without an `id` is named `<kind>-<number>`.
- Matching is literal text with wildcards, done by the workbench, never judged by an agent. A rule is no wider than its pattern.

There are three kinds of rule.

## Tool rules

`kind = "tool"` allows a tool request in a session.

- `tool` is one of Claude's tool names: `Bash`, `Edit`, `Write`, `MultiEdit`, `NotebookEdit`, `Read`, `Glob`, `Grep`. Codex's command approvals count as `Bash`. Codex's file changes name no files, so they always wait. The web tools are not among them, because a URL can carry anything out; nor are MCP tools, which may send or post.
- A `Bash` rule needs a `command`. A file tool's rule needs a `path` or a `cwd`. So a rule never allows a tool everywhere.
- `command` (Bash) and `path` (file tools) are patterns: `*` stands for any text, `?` for one character, `\*` and `\?` for themselves. A `path` is matched against the file's full path; `~` stands for the home folder.
- `cwd` limits the rule to sessions in that folder or below. A file tool's rule with `cwd` and no `path` holds only for files in that folder or below.
- `agent` limits the rule to `claude` or `codex`.
- Codex's command approvals are matched in the folder the command runs in (the request's `cwd`), not the session's.

When a rule allows a request, the conversation shows "Approved by rule <id>" with the command or file.

## Questions go back to the session that asked

When an assistant handling another session's ask needs a choice ("which pull request?"), the session that asked usually knows the answer. `kind = "ask"` names a pair whose questions go back to it:

- `from` is an assistant's folder, or a folder of sessions (the asking session is in it or below).
- `to` is the folder of the assistant that got the ask.

When the turn handling such an ask asks a question (Claude's AskUserQuestion, Codex's input request), the workbench sends the questions to the session that asked, numbered with their options, as an ask from the receiver. The asking session's answer (its last reply in the turn, or `reply`) answers the question: by number where it numbers them (`1: …`), the whole answer otherwise.

- The answer counts only while that very request still waits. An answer that comes after the user answered is kept with its message and wakes no one.
- A reply of exactly `ASK THE USER`, or a turn that failed, leaves the question to the user.
- The question stays on the user's screen meanwhile; whoever answers first answers it.
- The limits on asks between agents hold (depth, rounds, rate).
- Which questions were sent back is kept in memory: after a restart, a late answer only tells the user that the question waits for them.

## Routine rules

`kind = "routine"` with `routine = "<folder>/<name>"` lets a run of that assistant's routine that waits for approval go on by itself, but only when its command printed a first line that is exactly `auto-approve`.

- The script prints the marker before anything it fetched, so outside content cannot be it. The marker is taken out of what the agent gets.
- The assistant's own script decides (say, from a list of senders the user keeps in its settings). A background run cannot change the script, so outside content cannot change what goes through.
- Only routines in an assistant's files can be allowed so.

## What no rule can allow

Some requests always wait for the user, whatever the rules say. The floor is checked by the workbench before any rule, again when **Always allow this** adds a rule, and when `approvals suggest` proposes one.

**Only plain commands.** A command matches only if every word is made of letters, digits and `_ . / : @ % + , = ~ ^ -`. So none of these can match:

- shell control characters (`; & | < > $ \` ( ) { }`) or a line break;
- quotes, backslashes or wildcards, which make the shell read a word otherwise than it is written;
- an environment variable set before the command (`NAME=value`, such as `GIT_DIR=…`).

**Outward scripts.** An assistant lists in `outward` in its `assistant.toml` the scripts that send, post or pay (`outward = ["tools/send.py"]`). A command naming one is never matched: by any path that resolves to it, by its file name alone, or as a Python module (`python -m tools.send`).

**Guarded files.** No rule allows a file tool to change, nor a command to name, what decides what goes through without the user:

- `approvals.toml`, any `assistant.toml`, `settings.toml` or `config.toml`;
- the agents' settings (`settings.json`, `settings.local.json`);
- git's settings (`.gitconfig`, `git/config`);
- anything in a `.git`, `.claude` or `.codex` folder (git's hooks among them).

A command names a file by a word, by an option's value (`--target-directory=.git/hooks`) or by what follows a short option (`-o.git/x`). Paths are compared as they are on disk, links resolved. Reading a guarded file is not refused.

**git.** A git command matches only with a subcommand that neither pushes nor changes what git runs: `status`, `diff`, `log`, `show`, `add`, `commit`, `fetch`, `pull`, `branch`, `switch`, `checkout`, `restore`, `stash`, `tag`, `rebase`, `merge`, `reset`, `rev-parse`, `remote`, `clone`, `init`, `mv`, `rm`, `grep`, `blame`, `cherry-pick`, `revert`, `worktree`, `ls-files`, `describe`, `shortlog`, `reflog`.

- Never with `-c`, `--git-dir`, `--work-tree`, `--exec-path` or `--config-env`, and never `config`, an alias or another subcommand.
- `-C` must name a full path.
- The programs that push by themselves (`git-push`, `send-pack`, `http-push` and their `git-` forms) never match.
- `push` matches only when the command names its clone with `-C` and a full path (`git -C <full path> push …`), because the folder a session is in may have changed since it started, and only when that clone's pre-push hook is not the private-words check, which is put in the clones of public repositories.

**Paths.** A relative path is taken from the folder the command runs in: Codex's own `cwd` for its command approvals, the session's folder otherwise. On Windows, a path starting with `\` or `/` is on that folder's drive, and paths are compared with short names and case resolved.

**Always waits.** Plans, permission grants, MCP tools, MCP and agent questions outside a forwarded ask, the web tools, and Antigravity's requests always wait for the user.

## Always allow this

A tool request's card offers **Yes, and always allow this** where the floor allows it. Approving with it adds the exact rule to `shared/approvals.toml` and commits it:

- its tool, its command or file (escaped so that it matches only itself), its folder, and this computer (`computers`);
- the home folder written as `~`;
- an id made from all of these, so that the same rule can be added on another computer.

The rule is checked again in full when it is added (the outward scripts and the push target included). The card's offer uses a quicker check.

In the weekly tidy, Moss proposes rules from `approvals suggest`; one is added only when the user approves it.

## The approval log

Every approval the workbench gives by a rule, and every tool request the user approves by hand, is kept for 90 days with its session, rule, tool, command or file, and folder.

- `agent-workbench approvals log [--days 7]` lists them, by rule id or by hand.
- `agent-workbench approvals suggest` prints, as `[[rule]]` tables, what the user approved by hand three times or more in the last 7 days and no rule allows yet. They are rules to propose to the user, never to add unasked. A request the floor forbids, or one with nothing to make it exact (a Grep with no path), is not proposed.

## Trade-offs

- A mail (or any outside content a routine fetches) reaches an agent only after the user saw who sent it and approved, or after the assistant's own script let it through under a rule. What it says can still steer the run that reads it.
- Background runs cannot write anywhere else, such as a `reviews/` folder; an assistant that needs that does the work in a session.
- With Codex and Antigravity, a background run still commits and undoes whatever changed in the repository during the run, including a session's work elsewhere. Files git ignores are not checked for them; the assistants' own scripts and settings are tracked, so they are covered.
- Codex in its workspace sandbox can still read files outside the repository.
- An approval the user would give the same way again is given without them, and the record says by which rule. Removing the line from the file, or undoing its commit, takes it back.
- The floor makes some harmless commands wait (anything quoted or piped, a relative `git -C`). It is meant to be narrower than what the user would allow, never wider.
- Older workbenches refuse an `assistant.toml` with `outward`.
