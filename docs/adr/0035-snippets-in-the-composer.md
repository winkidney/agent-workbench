# ADR 0035: Snippets: "/s" inserts one, "/snippets" edits them

- Date: 2026-12-04
- Status: accepted

## Context

The user keeps short prompts and tricks that belong to no project: a strict review request, a commit-message instruction, a way to ask for a plan. They wanted to find and use them quickly from the composer, and to add, change and remove them without asking an agent, which costs a turn and may rewrite what it saves.

Two things the workbench already had did not fit as they were. The preview panel's editor (and `/api/text`) reaches only files in the session's own folder, and creates none; the user's wiki is in the repository of assistants (`shared/wiki/`), outside every project and outside Moss's own folder (`main/`). And the new-session page, where a snippet is most often the first message, has a plain text box with no command list.

## Decision

1. **One Markdown file in the wiki.** Snippets live in `shared/wiki/snippets.md` of the repository of assistants, so they are backed up and synced with the rest of it, and the user and Moss can read and change them as text. Each `## name` section is a snippet. A first `> ` line under it describes it, and the rest of the section, blank lines around it trimmed, is its text as written. Text before the first `##` is the file's own, `##` inside a code block is text, the first of two snippets with one name wins, and a snippet with no text is left out. The page parses the file (`web/src/composer/snippets.ts`); the server only reads and writes it.
2. **"/s " lists them, and a pick replaces the message.** `/s` is a workbench command for both agents. Typed with a space after it, on a single-line message, it opens the snippet list in place of the command list, filtered by the rest of the line: the name exactly, its start, anywhere in it, then the description, then the text. ↑/↓ choose. Enter, Tab or a click replaces the whole message with the snippet's text, the caret at its end, to be edited before sending. The new-session page and an assistant's page have the same list.
3. **"/s" is never sent.** Whatever the command catalog says (it may not have loaded, and the new-session page has none), a message that is `/s` alone opens the list, and `/s …` sent with the list closed is replaced by the best match, or stays in the box when nothing matches.
4. **"/snippets" edits the file without an agent.** It opens the preview panel's text editor in a dialog, so it works on every page: Save (Ctrl+S) writes the file, a change made elsewhere since it was opened is caught as in the panel, with Overwrite or Load the disk version, and unsaved changes ask before the dialog closes. A missing file opens as a short template and saving creates it.
5. **Its own endpoint, for that one file.** `GET /api/snippets` gives the file's text, stamp, whether it exists and its path; `PUT /api/snippets?stamp=…` saves it over the version read, or creates it with `stamp=new` only if nobody did since. After links are followed the file and its folder must be inside the repository of assistants; a dangling link is not created through. It must be UTF-8 text up to 1 MB. Without assistants set up the endpoint answers 404 and the list is empty.

## Consequences

- Snippets need the repository of assistants; without it `/s` lists nothing and `/snippets` says to set them up first.
- A save in the dialog is not committed by itself: like any change to `shared/`, Moss's evening repository sync (ADR 0022) commits it, and Agent Workbench pushes it.
- One list for all projects and agents. Snippets with placeholders, or saving a selection as a snippet, are left for later.
- Moss's procedure says to add a snippet to the file when the user asks to keep one, so the agent path and the page edit the same file.
