# ADR 0037: One repository on several computers, and the user's global agent rules

- Date: 2026-12-08
- Status: accepted; amends 0016 (Moss's definition also seeds the global rules and carries `work_digest.py`) and 0036 (the weekly tidy runs on every computer)

## Context

The repository of assistants is a git repository, and its owner clones it on several computers, each running Agent Workbench. Three things did not fit that:

- Every computer ran every routine. A mail check, a daily report or a reply to comments ran once per computer, and their sessions wrote the same `state/` files on both.
- Rules every agent session should follow (the user's engineering habits, and how a work session reaches the assistants) lived in `~/.agents/AGENTS.md` on one computer, outside any repository: not backed up, not on the other computers, and nobody kept it tidy.
- What holds only on one computer (paths, installed tools, a GPU) went into rules, the wiki or a CLI's memory, where the other computers read it as true for them.

Work sessions (Claude Code and Codex, outside the repository) also could not easily reach the assistants, and the assistants never saw what the user corrected in them.

## Decision

1. **A routine can name its computers.** A routine in `assistant.toml`, or its entry in the owner's `settings.toml`, may list `computers = ["<host>", …]`. A computer whose host name is not in the list (compared without case and without a domain) does not schedule it, and drops it if it had. No list: every computer, as before. The list lives in the repository, so every computer agrees.
2. **Global rules are the user's, with one block of the workbench's.** Agent Workbench writes `shared/agents/AGENTS.md` when it is missing: a short header and an empty "Your rules" section, and a block between `<!-- agent-workbench:begin … -->` and `<!-- agent-workbench:end -->` that tells any agent session how to ask the assistants (`agent-workbench ask main …`, `--wait` in a terminal) and to hand lasting lessons to Moss (`tell main "Remember: …"`). Each version replaces only that block; a file without the block is left alone. Moss keeps the rest, changing it only with the user's approval. `moss export` carries the block back, never the user's rules. Every agent session gets it as a copy, not a link: Agent Workbench writes it between `<!-- assistants:global-rules:begin … -->` and `<!-- assistants:global-rules:end -->` in `~/.agents/AGENTS.md` (Codex's `~/.codex/AGENTS.md` may link there; Claude Code imports it from `~/.claude/CLAUDE.md`) at each start and reload. Other programs that write that file change only their own part, never the repository, and Codex, which reads no imports, sees the rules. Only a file that already has the markers gets the copy; Moss adds them on each computer after asking.
3. **A page per computer.** `shared/machines/<hostname>.md` holds what is true only on that computer, and `Primary: yes` on exactly one. The shared rules tell every assistant to read and write such facts there.
4. **The weekly tidy on every computer.** Moss's "Weekly tidy" (0036) runs everywhere. Each computer distils its own work sessions (`tools/work_digest.py`: only what the user typed and each session's last reply, cut to a fixed budget, from Claude Code and Codex records outside the repository) into the wiki and proposals, and reports its own CLI memory folders that grew. The primary computer also tidies the wiki and the other assistants and asks the user about all proposals. A decision that must be applied on another computer waits in the proposals file, marked for it.

## Consequences

- A new computer starts with every routine on, as before; Moss's new-computer steps ask which routines that send, post or remind run where, and write `computers` in the assistants' `settings.toml`. An older Agent Workbench rejects `computers` as an unknown setting, so every computer should be updated first.
- Two computers can change the wiki in the same week; Repository sync rebases, and stops on a conflict.
- The global rules are versioned and backed up with the repository, and follow the user to every computer. A change reaches a computer's sessions at its next start or reload; what another program adds to `~/.agents/AGENTS.md` stays on that computer, and Moss can offer it as a proposal.
- The work digest reads session records only on the computer that has them and keeps nothing; the wiki gets lessons, never the records.
