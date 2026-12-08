# ADR 0036: Assistants learn with approval and forget what is stale, once a week

- Date: 2026-12-08
- Status: accepted; amends 0016 (Moss's definition also carries `memory_report.py`) and 0022 (a second weekly routine of Moss's reads every assistant's folder); amended by 0037 (it runs on every computer)

## Context

Every session of every assistant starts by reading its `state/handoff.md` and `state/loops.md`, and often the wiki's `index.md`. Nothing kept them small. After a few weeks of use a handoff can hold many kilobytes of finished work, `index.md` lines carry dated progress, wiki pages are sorted by date with states a newer one replaced, and lists of done items only grow. Each session pays for this in context, and old states read as current facts.

Assistants also did not learn. A correction or a preference the user repeated was kept only if the user asked for a rule, and an assistant that changed its own procedure from what it read (mail, web pages, other agents' messages) could be steered by injected text without the user noticing.

## Decision

1. **Small by rule.** The shared rules (`root/AGENTS.md`) say: history lives in `log.md`, `raw/` and git; `state/handoff.md` is rewritten each session, under about 2 KB; a list in `state/` that only grows keeps about 20 recent entries. Moss's procedure says a wiki page holds current facts grouped by subject, a Status section only the current state and lessons, and `index.md` one undated line per page.
2. **Learning is proposed, never applied alone.** When the user corrects an assistant, repeats a preference, or it repeats a job by hand, it adds a dated line to its own `state/proposals.md` with the rule or skill, its scope (`local` for this user's `AGENTS.local.md`, `definition` for everyone) and the evidence. It changes its rules only after the user decides. This works in background runs too, since `state/` is theirs (0021). Moss's ingest of a topic also writes proposals.
3. **One weekly tidy, run by Moss.** The routine "Weekly wiki check" becomes "Weekly tidy" (Sunday 10:00, in the template). Moss runs `tools/memory_report.py`, which reads every assistant's `state/` and the wiki and changes nothing. It prints files over budget (handoff 2 KB, other state files and wiki pages 8 KB; the user's snippets and bookmarks are exempt), overdue open items, waiting proposals, dated index lines, the three wiki pages unchanged the longest, and the bytes read every session. Moss lints and tidies the wiki and its own state, shrinking what is over budget without asking, in a commit of its own. It asks only the assistants the report names to tidy their own `state/` (each assistant owns its folder), and brings all proposals to the user in one conversation, one per step, then tells each assistant the decisions to apply.
4. **The script ships with Moss.** `main/tools/memory_report.py` and its test join Moss's definition (`moss/tools/`) like `repo_sync.py` (0022).

## Consequences

- The user approves every assistant's learning in one place, once a week; assistants with nothing to do are not woken.
- Deleting is safe to automate because git, `raw/` and `log.md` keep what went, the tidy is its own commit, and Moss reports what was removed. Preferences and decisions with their reasons are never deleted by a tidy.
- An approved `definition` change to a catalog assistant makes its `AGENTS.md` the user's own until it is sent to the catalog (0031); the assistant suggests that.
- A repository set up before this version keeps "Weekly wiki check" until the user or Moss renames the routine in `main/assistant.toml`.
