# Architecture decision records

Decisions that shape how the workbench behaves, why, and what they cost. Each record keeps its number; a later decision that changes one says so in both.

| No. | Decision | Status |
| --- | --- | --- |
| [0001](0001-live-view-never-stalls.md) | The live view never stalls, and the page never stops connecting | accepted |
| [0002](0002-plan-continues-in-the-mode-it-left.md) | An approved plan continues in the mode the session left for it | accepted |
| [0003](0003-side-chat-hides-and-closes.md) | A side chat hides without ending, and closes only when asked | accepted; decision 4 amended by 0005; panel and Esc amended by 0024 |
| [0004](0004-file-links-preview-or-locate.md) | A file link previews what the browser can show, and locates the rest in the file list | accepted; extended by 0007, amended by 0008 for media |
| [0005](0005-side-chat-steers-and-stops.md) | A side answer can be steered or stopped without closing the side chat | accepted |
| [0006](0006-terminal-tabs-live-until-closed.md) | A terminal tab lives until it is closed | accepted |
| [0007](0007-file-links-carry-a-line.md) | A file link may name lines, and a text file in the panel shows numbered lines | accepted |
| [0008](0008-media-shown-from-anywhere.md) | Images and videos a session names are shown wherever they are | accepted; amends 0004 for media |
| [0009](0009-routines-run-on-a-schedule.md) | Routines send messages and run commands on a schedule | accepted; a run can wait for approval (0021) |
| [0010](0010-assistants-are-folders.md) | An assistant is a folder in a repository of assistants | accepted |
| [0011](0011-background-runs-commit-and-undo.md) | Background runs keep the wiki, read outside content, and commit what they change | accepted; what they may change amended by 0021 |
| [0012](0012-agents-schedule-their-own-messages.md) | Agents schedule their own messages and hand tasks to assistants through a local command | accepted |
| [0013](0013-assistants-set-up-on-first-use.md) | Assistants are set up on first use; each picks its agent; Moss makes new ones | accepted; amends 0010 |
| [0014](0014-moss-welcomes-one-template.md) | Moss welcomes the user; assistants come from one template and are backed up to GitHub | accepted; amended by 0039 |
| [0015](0015-an-assistant-explains-itself.md) | An assistant explains itself: metadata, a home card, its own settings | accepted; decision 5 amended by 0020; amended by 0039 |
| [0016](0016-moss-ships-and-comes-back.md) | Moss ships with Agent Workbench and comes back from the user's repository | accepted; definition extended by 0022, 0036 and 0037 |
| [0017](0017-assistants-choose-their-session-settings.md) | Assistants choose their sessions' model, effort, mode and permissions | accepted |
| [0018](0018-keep-the-computer-awake.md) | Two switches keep the computer awake while the workbench runs | accepted |
| [0019](0019-assistants-start-sessions-on-request.md) | An assistant starts a separate session when the user asks for one | accepted |
| [0020](0020-assistants-ask-through-the-client.md) | Assistants ask the user through the client's question tool, one step at a time | accepted; amends 0015 |
| [0021](0021-outside-content-waits-and-background-runs-stay-in-their-folder.md) | Outside content waits for the user's approval, and background runs change only their own files | accepted; amends 0009 and 0011; decision 1 amended by 0023 and 0027; amended by 0040 |
| [0022](0022-moss-keeps-the-repository-committed.md) | Moss has the assistants commit their changes each evening | accepted; amends 0016; extended by 0036 |
| [0023](0023-the-preview-is-read-before-approve.md) | The preview shows on the assistant's page, and Approve waits for it | accepted; amends 0021; decision 2 amended by 0026 |
| [0024](0024-side-chat-shares-the-right-panel.md) | The side chat shares the right panel with the Outputs | accepted; amends 0003 |
| [0025](0025-claude-records-are-read-in-one-place.md) | Claude's records are read in one place, live and from the transcript | accepted |
| [0026](0026-preview-links-open-files-beside-it.md) | A preview's links to Markdown files beside it open in place | accepted; amends 0023 |
| [0027](0027-an-assistants-routine-work-takes-turns.md) | An assistant's routine work takes turns, and background runs keep to their own files | accepted; amends 0009, 0011 and 0021 |
| [0028](0028-install-and-restart-from-about.md) | Install and restart from Settings → About | accepted |
| [0029](0029-routine-replies-are-reports.md) | A routine's reply is a report, shown until seen | accepted |
| [0030](0030-assistant-icons.md) | An icon for each assistant, with its agent as a badge | accepted; amends 0015 |
| [0031](0031-assistants-install-from-catalogs.md) | Assistants install from catalogs; an assistant's definition and its owner's data are apart | accepted; amends 0010, 0013 and 0015; extends 0016 |
| [0032](0032-agents-ask-and-reply.md) | Agents ask and answer each other; "%" sends a message elsewhere | accepted; supersedes part of 0019; amends 0012; amended by 0040 |
| [0033](0033-forks-and-sessions-held-elsewhere.md) | Forks run in their own engine; a session held elsewhere can be ended there | accepted |
| [0034](0034-addresses-for-sessions-and-assistants.md) | Sessions and assistants have their own address | accepted |
| [0035](0035-snippets-in-the-composer.md) | Snippets: "/s" inserts one, "/snippets" edits them | accepted |
| [0036](0036-assistants-learn-and-forget-each-week.md) | Assistants learn with approval and forget what is stale, once a week | accepted; amends 0016 and 0022; amended by 0037 |
| [0037](0037-several-computers-and-global-rules.md) | One repository on several computers, and the user's global agent rules | accepted; amends 0016 and 0036 |
| [0038](0038-private-words-stay-out-of-public-repositories.md) | The user's private words stay out of public repositories | accepted; extends 0016 and 0031 |
| [0039](0039-cards-are-english-with-translations.md) | Assistant cards are English with optional translations; set up starts in the user's language | accepted; amends 0014 and 0015 |
| [0040](0040-standing-approvals.md) | Standing approvals the user wrote; questions go back to the session that asked | accepted; amends 0021 and 0032 |
