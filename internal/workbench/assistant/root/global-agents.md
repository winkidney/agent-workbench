# Global agent rules

Every agent session on every computer reads this file: Agent Workbench copies it into `~/.agents/AGENTS.md` between two marker lines (Moss offers to add them), which Codex and Claude Code read. It is yours and grows with you: Moss adds a rule only after you approve it, and removes rules that turned out not to matter. Only habits true for every project belong here: a project's rules go in that project, and what holds only on one computer in `~/assistants/shared/machines/<hostname>.md`.

## Your rules

<!-- agent-workbench:begin (updated with Agent Workbench; edit outside this block) -->
## Your assistants (Agent Workbench)

- **Ask, do not guess.** The user's assistants live in `~/assistants`; Moss (`main`) keeps what is known about the user. For the user's background, preferences or lessons from other projects, ask Moss; for a job another assistant owns (mail, files, calendar…), ask that one: `agent-workbench ask main "<question>"`. In an Agent Workbench session use `"$AGENT_WORKBENCH_BIN"` and no `--wait` (the answer comes back as a message); in a terminal add `--wait 10m`. `agent-workbench sessions` lists who you can reach. Do not read the assistants' folders or the whole wiki into your context.
- **Decisions and design docs.** Write an ADR (`docs/adr/NNNN-*.md`, status `proposed`) only while a change is planned: the options, the choice and its cost. Once it has landed, write what is now true, with its reasons, in the topic's design page (`docs/design/<topic>.md`, rewritten in place, listed in `docs/design/README.md`), point code and docs at that page, and delete the ADR: git keeps the history. Landed ADRs of an area you change: offer to convert them the same way, as a change of its own, and do it only once the user agrees. A project whose own AGENTS.md or contributing guide says otherwise follows its own rule.
- **What lasts.** Your CLI's memory and project notes are for this project and this computer. A decision that lasts goes in the project's docs. A lesson worth more than this project goes to Moss: `agent-workbench tell main "Remember: <lesson>"` (knowledge only: no hosts, accounts, keys, customers or people's names).
<!-- agent-workbench:end -->
