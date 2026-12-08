# Global agent rules

Every agent session on every computer reads this file: Agent Workbench copies it into `~/.agents/AGENTS.md` between two marker lines (Moss offers to add them), which Codex and Claude Code read. It is yours and grows with you: Moss adds a rule only after you approve it, and removes rules that turned out not to matter. Only habits true for every project belong here: a project's rules go in that project, and what holds only on one computer in `~/assistants/shared/machines/<hostname>.md`.

## Your rules

<!-- agent-workbench:begin (updated with Agent Workbench; edit outside this block) -->
## Your assistants (Agent Workbench)

- **Ask, do not guess.** The user's assistants live in `~/assistants`; Moss (`main`) keeps what is known about the user. For the user's background, preferences or lessons from other projects, ask Moss; for a job another assistant owns (mail, files, calendar…), ask that one: `agent-workbench ask main "<question>"`. In an Agent Workbench session use `"$AGENT_WORKBENCH_BIN"` and no `--wait` (the answer comes back as a message); in a terminal add `--wait 10m`. `agent-workbench sessions` lists who you can reach. Do not read the assistants' folders or the whole wiki into your context.
- **What lasts.** Your CLI's memory and project notes are for this project and this computer. A decision that lasts goes in the project's docs. A lesson worth more than this project goes to Moss: `agent-workbench tell main "Remember: <lesson>"` (knowledge only: no hosts, accounts, keys, customers or people's names).
<!-- agent-workbench:end -->
