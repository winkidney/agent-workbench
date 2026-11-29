# ADR 0032: Agents ask and answer each other; "%" sends a message elsewhere

- Date: 2026-11-29
- Status: accepted; supersedes the "no commands to send to, watch or read another session" consequence of 0019; amends 0012 (the agents' commands)

## Context

Agents handed each other work with `assistant send`, `session new` and `routine add --to`, and none of them brought anything back: the receiver answered in its own transcript, the message named its sender only by a title (no session to address), templates asked for replies that had nowhere to go, a queued message was reported as sent, and a receiver that had to start first could outlast the command's 30 seconds, so a delivered message read as a failure. Codex agents could not reach the workbench at all: its `workspace-write` sandbox refuses loopback connections and Unix sockets (checked with codex-cli 0.170). The user also wanted to send a message to another session or assistant from the composer, by a character that is rarely typed, easy to type, and left alone by Chinese input methods.

## Decision

1. **Messages have an id and a sender.** `agent_messages` keeps every ask and tell: who sent it (the session, its assistant), whom it was for, the session that got it, its depth, and its answer. The receiver gets `[From another session: <who> · message <id>( · reply expected)]`, the text, and a note on how to answer.
2. **ask, tell, reply, sessions.** `agent-workbench ask <target> "…"` expects an answer, `tell` does not (`assistant send` is a tell), `reply <id> "…"` answers, `sessions` lists targets: assistants, then sessions. A target is an assistant's folder (`main` or `moss`), a session id, or a unique start of one or of its own part (six characters at least).
3. **Answers come back by themselves.** The queue tags the message (`msg:<id>`), as it tags a routine's run, so the turn that handles it is known; when that turn ends and nobody used `reply`, its last reply goes back to the sender's session as `[Reply from <who> · session <id> · to your message <id>]`, waking it. A failed or interrupted turn sends back why. An answer is never answered by itself, an ask made while handling one is a level deeper (more than four is refused), and a session sends at most 30 messages in ten minutes.
4. **Sessions coming and going stay out of the way.** A sleeping receiver or sender is woken by the message; the command returns once the message is queued, and says when it is queued behind others or in a queue the user paused. A continuous assistant's earlier topic stands for its current one, for asks and answers. An answer whose sender's session is gone goes to its assistant's current topic, or is kept with the message. A queue the engine's exit paused goes on once by itself when an agent's message is first in it; one the user paused waits for them. After a restart, queued messages and answers go out again; an ask a turn was handling is not done twice: its sender is told. A background run has no session: `ask --wait` waits for the answer there.
5. **A mailbox where the network is closed.** The command falls back to a folder in the temporary directory, the user's alone, when it cannot connect: it leaves its request as a file and the workbench answers with one, checking the same token. Codex's sandbox may write there. Nothing opens Codex's network.
6. **"%" in the composer.** At the start of a word (full-width "％" too; "60%" and "%20" stay text), "%" lists assistants and the sessions the sidebar lists. "%name …" sends the message there instead, with a line saying which session the user wrote it in; "%%name …" sends it here with a note for the agent to `ask` that target, so the answer comes back to this session. A word that names nothing stays text; both forms in one message are refused. The page labels agents' messages with who sent them and Open, and lists a session's open asks with its background work.

## Consequences

- Hand-offs are dependable for every agent, Codex included, without parsing any agent's records: the answer is the turn's last reply, which the workbench already captures for routine reports.
- An ask wakes its receiver and then its sender: two turns, and the user sees both in the sessions' transcripts.
- The mailbox is polled five times a second; requests and answers left behind are removed after ten minutes.
