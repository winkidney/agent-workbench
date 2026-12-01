# ADR 0034: Sessions and assistants have their own address

- Date: 2026-12-01
- Status: accepted

## Context

The page's address was always `/`. What was open lived only in the page's memory, so a reload or a new tab opened the first session of the list, a session could not be bookmarked or passed on, and Back left the workbench.

The server already answers any address outside `/api/` and `/assets/` with the page, and the page names its files by absolute paths.

## Decision

1. **The address is what is on screen** (`web/src/lib/route.ts`). A session is `/session/<id>`, its id as the workbench names it, with the agent's colon left readable. An assistant's ongoing conversation, and the card for a new message to an assistant, is `/assistant/<folder>`. The new session page is `/`. An assistant's earlier topics are sessions like any other.
2. **An assistant's address names the assistant, not a topic.** Opening it asks the workbench for the assistant as the sidebar does: its conversation of the moment, or a new message. A topic that ended stays reachable by its session address.
3. **The user going somewhere adds to the history; the rest replaces.** Choosing a session (sidebar, notification, a link in a conversation, `/fork`), an assistant or a new session pushes an entry, so Back and Forward go between them. Loading the page, a Claude fork taking its own id, a deleted session's page and a new session getting its id replace the current one. An unsaved edit in the preview panel keeps the page where it was on Back too.
4. **Not found is the page's to say.** On loading, a session address the workbench's list lacks, an assistant the workbench refuses to open, or any other address, shows "not found" with **Back to home** (the first session, as `/` opens), and the address stays as it was. A session the workbench finds later opens by itself. The server cannot answer 404 itself: whether a session exists is known only to a signed-in page, and a browser that is not paired yet keeps its address, which opens once it is.
5. The page answers any other address with its HTML, typed as such.

## Consequences

- Links to sessions and assistants can be kept and shared between the user's own browsers; they open nothing for anyone who cannot sign in.
- Session ids now appear in addresses, so in the browser's history; they were already in the page's requests.
