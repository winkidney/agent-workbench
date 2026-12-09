# Design

How Agent Workbench behaves now, and why: one page per topic. A page says what is true and is rewritten in place when it changes; git keeps its history. A change being planned may have an ADR in [docs/adr](../adr/README.md) until it lands.

| Page | Covers |
| --- | --- |
| [Sessions](sessions.md) | The live view, Claude's records, plans, forks, sessions held by other clients, addresses |
| [Side chat](side-chat.md) | Hiding and closing, the right panel, steering and stopping an answer |
| [Preview panel](preview-panel.md) | File links and lines, images and videos, terminal tabs |
| [Composer](composer.md) | Snippets |
| [Assistants](assistants.md) | The folder and its files, setup, the card and its languages, settings and session options, icons, catalogs |
| [Moss and memory](moss-and-memory.md) | Moss's definition and updates, backup and repository sync, background runs, the wiki, the weekly tidy |
| [Routines](routines.md) | Schedules, agents' own routines, approval and the preview, turns per assistant, reports |
| [Outside content and approvals](outside-content-and-approvals.md) | What waits for the user, what a background run may change, standing approvals |
| [Agent messages](agent-messages.md) | ask, tell and reply between sessions and assistants; "%" in the composer |
| [Computers and private words](computers-and-private-words.md) | One repository on several computers, the global agent rules, private words |
| [This computer](this-computer.md) | Keeping the computer awake, installing a release and restarting |
