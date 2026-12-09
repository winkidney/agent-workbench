// Messages agents send each other (docs/architecture.md#agent-messages), as the receiver gets them:
// "[From another session: <who> · message <id>( · reply expected)]" and
// "[Reply from <who> · session <id> · to your message <id>]". The page
// shows who and a link instead of the header and the workbench's note.

export type AgentLabel = {
  kind: "from" | "reply";
  who: string;
  message: string;
  expects: boolean;
  rest: string;
};

const FROM =
  /^\[From another session: (.+?) · message (m-[0-9a-z]+)( · reply expected)?\]\n\n([\s\S]*)$/;
const REPLY =
  /^\[Reply from (.+?) · session \S+ · to your message (m-[0-9a-z]+)\]\n\n([\s\S]*)$/;
const NOTE = /\n\n\(Workbench: [^\n]*\)\s*$/;

export function agentLabel(text: string): AgentLabel | null {
  const f = FROM.exec(text);
  if (f)
    return {
      kind: "from",
      who: f[1],
      message: f[2],
      expects: !!f[3],
      rest: f[4].replace(NOTE, ""),
    };
  const r = REPLY.exec(text);
  if (r)
    return {
      kind: "reply",
      who: r[1],
      message: r[2],
      expects: false,
      rest: r[3],
    };
  return null;
}
