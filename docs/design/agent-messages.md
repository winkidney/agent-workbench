# Agent messages

How agents, and the user from the composer, send messages to other sessions and assistants, and how answers come back.

## Ask, tell, reply

Agents hand each other work and need the result back. Every agent, Codex included, reaches the workbench through the `agent-workbench` command:

- `agent-workbench ask <target> "…"` sends a message that expects an answer.
- `agent-workbench tell <target> "…"` sends one that does not. `assistant send` is a tell.
- `agent-workbench reply <id> "…"` answers a message, separately or later.
- `agent-workbench sessions` lists targets: assistants first, then the latest sessions (`--all` for every one).

A target is an assistant's folder (`main` or `moss` for Moss), an assistant's name, a session id, or a unique start of an id or of its own part after `claude:` / `codex:` (six characters at least). A turned-off assistant, an archived session, a subagent's session and the sender's own session (or its assistant's ongoing conversation) are refused. A message holds at most 8 KB.

`agent_messages` keeps every ask and tell for a month: who sent it (the session and its assistant), whom it was for, the session that got it, its depth and rounds, and its answer. The receiver gets `[From another session: <who> · message <id> · reply expected]` (without "reply expected" for a tell), the text, and a note on how to answer. The shared rules tell the receiver that its last reply goes back to the sender, so it writes that reply for the sender and never passes the text to the user as theirs.

## Answers come back by themselves

The queue tags a message (`msg:<id>`), as it tags a routine's run, so the turn that handles it is known. When that turn ends and nobody used `reply`, its last reply goes back to the sender's session as `[Reply from <who> · session <id> · to your message <id>]`, waking it. A turn that failed, or ended without a reply, sends back why. A later `reply` adds to the first answer.

Hand-offs are dependable this way for every agent without parsing any agent's records: the answer is the turn's last reply, which the workbench already captures for routine reports.

When the receiver, handling an ask, asks the user a question, the question can go back to the asking session instead, under the user's rules: [outside-content-and-approvals.md](./outside-content-and-approvals.md).

## Limits on agents asking each other

Agents could otherwise pass a question on, or ask each other back, without end:

- An answer is never answered by itself.
- An ask made while handling one is a level deeper; deeper than four is refused.
- An ask made while handling the answer to one is one more round at the same level, so an agent can work through steps with another. More than twenty rounds in a row are refused; a level deeper starts its own rounds.
- At most 60 messages come of one message sent outside any message's turn. Both kinds of ask can follow any message, so the two limits alone would allow tens of thousands.
- A turn of the user's starts the count again.
- A session sends at most 30 messages in ten minutes.

A refusal tells the agent to report what it has to the user, who can tell it to go on.

## Sessions coming and going

- A sleeping receiver or sender is woken by the message. The command returns once the message is queued, and says when it is queued behind others or in a queue the user paused, so a receiver that has to start first never makes a delivered message look like a failure.
- A continuous assistant's earlier topic stands for its current one, for asks and for answers. An answer whose sender's session is gone or archived goes to its assistant's current topic with the question quoted, or is kept with the message.
- A queue the engine's exit paused goes on once by itself when an agent's message is first in it. One the user paused waits for them.
- After a restart, queued messages and answers go out again. An ask a turn was handling is not done twice: its sender is told to check the receiver's session.
- A caller without a session, such as a terminal, uses `ask --wait <duration>` (at most 30 minutes) to wait for the answer where it is; inside a workbench session, `--wait` is not used, since the answer comes back as a message. A background run does not send messages: it leaves what needs another assistant in its `state/` for its next session.

## The mailbox when the network is closed

Codex's `workspace-write` sandbox refuses loopback connections and Unix sockets, but lets an agent write to the temporary directory. When the command cannot connect, it falls back to a folder there that only the user can open: it leaves its request as a file, and the workbench answers with one, checking the same token as over HTTP ([routines.md](./routines.md#the-local-endpoint)). Nothing opens Codex's network.

## Sending elsewhere from the composer

The user can send a message to another session or assistant from the composer with `%`, a character that is rarely typed, easy to type, and left alone by Chinese input methods.

- `%` (or full-width `％`) at the start of a word lists assistants and the sessions the sidebar lists. It counts after the start, a space, Chinese text, punctuation or an opening bracket or quote; `60%` and `%20` stay text. A session's name there is the first eight characters of its own id.
- `%name …` sends the message, without the names, to each target instead of this session, with a line saying which session the user wrote it in.
- `%%name …` sends it here, with a note for the agent to `ask` that target, so the answer comes back to this session and the agent carries on.
- A word that names nothing stays text. Both forms in one message are refused.
- The page labels agents' messages with who sent them and **Open**, and lists a session's open asks with its background work.

## Trade-offs

- An ask wakes its receiver and then its sender: two turns, and the user sees both in the sessions' transcripts.
- The mailbox is polled five times a second; requests and answers left behind are removed after ten minutes.
- The limits can stop a long legitimate exchange between agents; the user then tells them to go on.
