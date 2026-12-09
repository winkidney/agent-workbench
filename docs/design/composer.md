# Composer

Snippets in the composer: where they are kept, how `/s` inserts one, and how `/snippets` edits them without an agent.

## The snippets file

Snippets are short prompts the user keeps for every project and agent (a strict review request, a commit-message instruction, a way to ask for a plan). They live in one Markdown file, `shared/wiki/snippets.md` in the repository of assistants, so that they are backed up and synced with the rest of it, and the user and Moss can read and change them as text. Moss's procedure adds a snippet to this file when the user asks to keep one, so the agent and the page edit the same file.

- Each `## name` section is a snippet. A first `> ` line under it describes it, and the rest of the section, blank lines around it trimmed, is its text as written.
- Text before the first `##` is the file's own. `##` inside a code block is text.
- The first of two snippets with one name wins, and a snippet with no text is left out.
- The page parses the file (`web/src/composer/snippets.ts`); the server only reads and writes it.

## Inserting a snippet

- **`/s ` lists them, and a pick replaces the message.** `/s` is a workbench command for every agent. Typed with a space after it, on a single-line message, it opens the snippet list in place of the command list, filtered by the rest of the line: the name exactly, its start, anywhere in it, then the description, then the text. ↑/↓ choose. Enter, Tab or a click replaces the whole message with the snippet's text, the caret at its end, to be edited before sending.
- **The new-session page and an assistant's page have the same list**, since a snippet is most often a first message.
- **`/s` is never sent.** Whatever the command catalog says (it may not have loaded, and the new-session page has none), a message that is `/s` alone opens the list, and `/s …` sent with the list closed is replaced by the best match, or stays in the box when nothing matches.

## Editing snippets

`/snippets` edits the file without an agent, because asking one costs a turn and may rewrite what it saves.

- It opens the preview panel's text editor in a dialog, so it works on every page, including those without a preview panel.
- Save (Ctrl+S) writes the file. A change made elsewhere since it was opened is caught as in the panel, with Overwrite or Load the disk version. Unsaved changes ask before the dialog closes.
- A missing file opens as a short template, and saving creates it.
- A save is not committed by itself: like any change to `shared/`, the evening repository sync commits it, and Agent Workbench pushes it.

## The snippets endpoint

The preview panel's editor (`/api/text`) reaches only files in the session's own folder and creates none, and the snippets file is outside every project and outside Moss's own folder. So the snippets file has its own endpoint, for that one file (`internal/workbench/snippets.go`).

- `GET /api/snippets` gives the file's text, stamp, whether it exists and its path.
- `PUT /api/snippets?stamp=…` saves it over the version read, or creates it with `stamp=new` only if nobody did since.
- After links are followed, the file and its folder must be inside the repository of assistants; a dangling link is not created through. The file must be UTF-8 text up to 1 MB.
- Without assistants set up, the endpoint answers 404 and the list is empty.

## Trade-offs

- Snippets need the repository of assistants; without it `/s` lists nothing and `/snippets` says to set them up first.
- There is one list for all projects and agents.
- Snippets have no placeholders, and a selection cannot be saved as a snippet.
