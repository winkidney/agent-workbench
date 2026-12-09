# Side chat

How a side chat lives beside its session: hiding and closing, the right panel it shares with the Outputs, what a running answer shows, and steering and stopping it.

## What a side chat holds

A side chat holds resources in its parent session's engine: a side request (Claude) or a forked thread (Codex), and the parent engine stays awake while it lives. Closing it releases them and turns it into a read-only record. If the parent engine exits, its side chats end too, and their records stay read only.

## Hiding and closing

Hiding and closing are separate, so that a side chat can be put out of the way and come back without being released.

- **Hiding** (Esc in the side chat, the panel's hide button, or the header's side chat button) only hides the panel. The side chat, its stream and an unsent draft stay.
- **Closing** (the panel's close button, confirmed) releases the side chat and keeps its read-only record in view. Closing is the only way to release a side chat; Esc never asks to close one.
- **The panel belongs to its session.** Each session remembers whether its side chat shows. The panel stays mounted while its session is open, shown or hidden, and is released when another session is opened.
- **The header says when a side chat lives.** While the panel is hidden, the side chat button carries a dot: green for a live side chat, pulsing amber while it works on an answer. A hidden side chat keeps its parent engine awake, and the dot makes that visible.

## The right panel and the Outputs

The right column shows either a session's side chat or the Outputs, so the side chat never covers the conversation or the Outputs.

- **The header's two buttons work like tabs.** The one showing is pressed, and clicking it hides the column; clicking the other switches to it. Hiding the side chat brings the Outputs back if they were open.
- **Opening a file or a link shows the Outputs.** The side chat keeps going behind, and its button carries the dot.
- **The Outputs stay mounted** while the side chat shows in their place, so preview tabs and an unsaved edit stay.
- **The width is dragged and remembered**, as for the Outputs. The side chat has its own width (480px until dragged; a double-click returns to it). Which sessions show their side chat is remembered per browser.
- **One look.** Both panels have the same 48px heading (icon, name, ghost buttons, a hide button) and background. On a narrow screen both are the same drawer under the header, and only one drawer (sessions, Outputs or side chat) is open at a time.

## Esc in the side chat

Esc follows focus. In the side chat, Esc stops a running answer from its box, and otherwise hides the panel. In the conversation, Esc interrupts the turn. The panel is a complementary region, not a dialog, because the conversation's Esc handler steps aside while a dialog is on the page.

## A running answer

A Claude side question answers in one piece, and a sleeping parent engine first has to start, so an answer can take tens of seconds before anything arrives. The panel says what it waits on.

- A side chat records when its question was sent (`since`) and what it waits on (`phase`: `waking` while the parent engine starts, then `answering`). The panel shows the conversation's status line with that and the elapsed time.
- A sent message shows at once, marked as sending, until the server's copy arrives.
- The box stays editable while an answer runs.

## Steering and stopping an answer

A side answer can run for minutes (Codex runs tools and may start subagents), so it can be corrected or given up without closing the side chat.

- **A message sent while Codex answers steers that answer.** The side chat sends it with `turn/steer` to the side's own thread, naming the running turn, as the main conversation does. It shows in the record marked as steered. While the parent engine is still waking, or before the turn has started, the message is refused and stays in the box; so is one sent while a request of the answer waits for the user.
- **Other agents' side answers are not steered.** Claude answers a side question in one request; a message sent meanwhile is refused with a hint to stop the answer first.
- **Stop ends the answer, not the side chat.** While an answer runs, the box shows a stop button next to send. It interrupts the Codex turn (`turn/interrupt`), cancels the Claude request (`control_cancel_request`), or, before either has started, stops waking or forking. The side chat goes back to idle with a "Stopped" line and no error. The question comes back to the box, unless something else is written there, to be edited and asked again.
- **A stop that arrives before Codex names its turn is remembered:** the side either never starts the turn, or interrupts it as soon as it starts.
- **A request that does not answer its cancellation within 5 seconds is no longer waited on.**
- **A question card's interrupt stops the answer.** In a side chat, interrupting from a question or approval card stops the answer instead of asking to close the side chat.

## The side stream

The side chat's stream is pushed, so a sent message and each change show at once. It wakes on every change, as the conversation stream does, sends the side chat's status only when it changed, and keeps the connection with a comment every 15 seconds. Opening a session reads its side chat list once, and a live side chat's stream stays open while that session is open, shown or not.

## Trade-offs

- A hidden or stopped side chat keeps its parent engine awake until it is closed.
- The side chat and the Outputs cannot be seen side by side; a file opened from a side answer switches the column to the Outputs.
- With the sidebar open on a 1280px screen, the side chat grows to about 570px at most, so that the conversation keeps its minimum width.
