package workbench

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Two Codex sessions, ready: "codex:na" asks "codex:nb".
func messagePair(t *testing.T) (*Manager, *fakeProcess, func(thread string) []string, func(id, text, status string)) {
	t.Helper()
	m, p := fixture(t)
	for _, n := range []string{"na", "nb"} {
		s, _ := m.Create("codex", t.TempDir(), n)
		if err := m.Start(s.ID); err != nil {
			t.Fatal(err)
		}
		gen := m.sessions[s.ID].generation
		m.receive(s.ID, gen, map[string]any{"id": "init", "result": map[string]any{}})
		m.receive(s.ID, gen, map[string]any{"id": "thread", "result": map[string]any{"thread": map[string]any{"id": n}}})
	}
	sent := func(thread string) []string {
		p.mu.Lock()
		defer p.mu.Unlock()
		var out []string
		for _, in := range p.in {
			params := obj(in["params"])
			if in["method"] == "turn/start" && params["threadId"] == thread {
				out = append(out, str(obj(params["input"].([]any)[0])["text"]))
			}
		}
		return out
	}
	// The session's turn says text and ends with status.
	end := func(id, text, status string) {
		m.mu.Lock()
		gen := m.find(id).generation
		m.mu.Unlock()
		if text != "" {
			m.receive(id, gen, map[string]any{"method": "item/completed", "params": map[string]any{"item": map[string]any{"type": "agentMessage", "text": text}}})
		}
		m.receive(id, gen, map[string]any{"method": "turn/completed", "params": map[string]any{"turn": map[string]any{"status": status}}})
	}
	return m, p, sent, end
}

func msgWait(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out: %s", what)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// An ask's answer comes back to the asking session by itself: the
// receiver's last reply in the turn that handled it.
func TestAnAskIsAnsweredByItself(t *testing.T) {
	m, _, sent, end := messagePair(t)
	res, err := m.AgentAsk(AgentMessageRequest{Caller: "codex:na", To: "codex:nb", Text: "What is the build status?", Ask: true})
	if err != nil {
		t.Fatal(err)
	}
	id := res.Message.ID
	msgWait(t, "the ask reached nb", func() bool { return len(sent("nb")) == 1 })
	got := sent("nb")[0]
	if !strings.Contains(got, "· message "+id+" · reply expected]") || !strings.Contains(got, "What is the build status?") || !strings.Contains(got, "reply "+id) {
		t.Fatalf("receiver got %q", got)
	}
	msgWait(t, "working", func() bool { v, _ := m.store.message(id); return v.Status == "working" })
	end("codex:nb", "The build is green.", "completed")
	msgWait(t, "the answer reached na", func() bool { return len(sent("na")) == 1 })
	back := sent("na")[0]
	if !strings.HasPrefix(back, "[Reply from ") || !strings.Contains(back, "to your message "+id+"]") || !strings.HasSuffix(back, "The build is green.") || !strings.Contains(back, "· session nb ·") {
		t.Fatalf("sender got %q", back)
	}
	v, _ := m.AgentMessageNow(id)
	if v.Status != "answered" || v.Reply != "The build is green." || v.ToSession != "codex:nb" {
		t.Fatalf("message %+v", v)
	}
	// The answer is not itself answered again.
	end("codex:na", "Thanks.", "completed")
	time.Sleep(100 * time.Millisecond)
	if n := len(sent("nb")); n != 1 {
		t.Fatalf("nb got %d messages", n)
	}
}

// An answer sent with reply goes back once; the turn's end sends nothing
// more. A failed turn sends back why. A tell gets no answer.
func TestRepliesFailuresAndTells(t *testing.T) {
	m, _, sent, end := messagePair(t)
	res, _ := m.AgentAsk(AgentMessageRequest{Caller: "codex:na", To: "codex:nb", Text: "One?", Ask: true})
	msgWait(t, "ask", func() bool { return len(sent("nb")) == 1 })
	if _, err := m.AgentReply("codex:nb", res.Message.ID, "Explicitly: one."); err != nil {
		t.Fatal(err)
	}
	end("codex:nb", "Done with that.", "completed")
	msgWait(t, "answer", func() bool { return len(sent("na")) == 1 })
	end("codex:na", "", "completed")
	time.Sleep(100 * time.Millisecond)
	if got := sent("na"); len(got) != 1 || !strings.HasSuffix(got[0], "Explicitly: one.") {
		t.Fatalf("sender got %q", got)
	}

	res, _ = m.AgentAsk(AgentMessageRequest{Caller: "codex:na", To: "codex:nb", Text: "Two?", Ask: true})
	msgWait(t, "second ask", func() bool { return len(sent("nb")) == 2 })
	end("codex:nb", "", "failed")
	msgWait(t, "failure note", func() bool { return len(sent("na")) == 2 })
	if got := sent("na")[1]; !strings.Contains(got, "(Workbench: no answer: the turn failed.") {
		t.Fatalf("failure note %q", got)
	}
	if v, _ := m.store.message(res.Message.ID); v.Status != "failed" {
		t.Fatalf("status %s", v.Status)
	}
	end("codex:na", "", "completed")

	if _, err := m.AgentAsk(AgentMessageRequest{Caller: "codex:na", To: "codex:nb", Text: "FYI"}); err != nil {
		t.Fatal(err)
	}
	msgWait(t, "tell", func() bool { return len(sent("nb")) == 3 })
	if !strings.Contains(sent("nb")[2], "no answer is expected") {
		t.Fatalf("tell %q", sent("nb")[2])
	}
	end("codex:nb", "Noted.", "completed")
	time.Sleep(100 * time.Millisecond)
	if n := len(sent("na")); n != 2 {
		t.Fatalf("a tell was answered: %d", n)
	}
}

// Asks in a chain stop at the depth limit; targets are checked.
func TestAsksAreLimited(t *testing.T) {
	m, _, sent, _ := messagePair(t)
	deep := AgentMessage{ID: "m-deep", Kind: "ask", Depth: messageDepthMax, Created: time.Now().UTC().Format(time.RFC3339Nano), Status: "working"}
	m.store.saveMessage(deep)
	m.mu.Lock()
	m.find("codex:nb").routineRun = msgTag + "m-deep"
	m.mu.Unlock()
	if _, err := m.AgentAsk(AgentMessageRequest{Caller: "codex:nb", To: "codex:na", Text: "And you?", Ask: true}); err == nil || !strings.Contains(err.Error(), "agents in a row") {
		t.Fatalf("a deep ask: %v", err)
	}
	long := AgentMessage{ID: "m-long", Kind: "ask", Rounds: messageRoundsMax, Created: time.Now().UTC().Format(time.RFC3339Nano), Status: "answered"}
	m.store.saveMessage(long)
	m.mu.Lock()
	m.find("codex:nb").routineRun = repTag + "m-long"
	m.mu.Unlock()
	if _, err := m.AgentAsk(AgentMessageRequest{Caller: "codex:nb", To: "codex:na", Text: "Next?", Ask: true}); err == nil || !strings.Contains(err.Error(), "each after an answer") || !strings.Contains(err.Error(), "the user, who can tell you to go on") {
		t.Fatalf("a long run of asks: %v", err)
	}
	// However the asks went, no more than messageTreeMax come of one.
	now := time.Now().UTC().Format(time.RFC3339Nano)
	m.store.saveMessage(AgentMessage{ID: "m-root", Kind: "ask", Created: now, Status: "answered"})
	for i := 1; i < messageTreeMax; i++ {
		m.store.saveMessage(AgentMessage{ID: fmt.Sprintf("m-t%d", i), Kind: "ask", Root: "m-root", Depth: 1, Created: now, Status: "answered"})
	}
	m.mu.Lock()
	m.find("codex:nb").routineRun = msgTag + "m-t1"
	m.mu.Unlock()
	if _, err := m.AgentAsk(AgentMessageRequest{Caller: "codex:nb", To: "codex:na", Text: "More?", Ask: true}); err == nil || !strings.Contains(err.Error(), "already came of one message") {
		t.Fatalf("a large tree of asks: %v", err)
	}
	m.mu.Lock()
	m.find("codex:nb").routineRun = ""
	m.mu.Unlock()
	for _, to := range []string{"", "nobody", "codex:n", "codex:na"} {
		if _, err := m.AgentAsk(AgentMessageRequest{Caller: "codex:na", To: to, Text: "x"}); err == nil {
			t.Errorf("target %q accepted", to)
		}
	}
	if len(sent("na")) != 0 {
		t.Fatal("a refused message was sent")
	}
}

// An agent working through steps with another, asking the next one as
// each answer comes, stays at one level: more rounds than the depth limit
// go through. Asking back while handling an ask is a level deeper.
func TestAsksAfterAnswersAreRounds(t *testing.T) {
	m, _, sent, end := messagePair(t)
	var first, last string
	for i := 0; i < 6; i++ {
		if i > 0 {
			msgWait(t, "the answer is being handled", func() bool {
				m.mu.Lock()
				defer m.mu.Unlock()
				return m.find("codex:na").routineRun == repTag+last
			})
		}
		res, err := m.AgentAsk(AgentMessageRequest{Caller: "codex:na", To: "codex:nb", Text: fmt.Sprintf("Step %d?", i+1), Ask: true})
		if err != nil {
			t.Fatalf("step %d: %v", i+1, err)
		}
		if i == 0 {
			first = res.Message.ID
		}
		if v := res.Message; v.Depth != 0 || v.Rounds != i || v.Root != first {
			t.Fatalf("step %d: depth %d, rounds %d, root %s", i+1, v.Depth, v.Rounds, v.Root)
		}
		last = res.Message.ID
		if i > 0 {
			end("codex:na", "", "completed")
		}
		msgWait(t, "the step reached nb", func() bool { return len(sent("nb")) == i+1 })
		if i == 5 {
			break
		}
		end("codex:nb", fmt.Sprintf("Step %d done.", i+1), "completed")
		msgWait(t, "the answer reached na", func() bool { return len(sent("na")) == i+1 })
	}
	msgWait(t, "nb handles the last step", func() bool {
		m.mu.Lock()
		defer m.mu.Unlock()
		return m.find("codex:nb").routineRun == msgTag+last
	})
	res, err := m.AgentAsk(AgentMessageRequest{Caller: "codex:nb", To: "codex:na", Text: "Which build?", Ask: true})
	if err != nil {
		t.Fatal(err)
	}
	if v := res.Message; v.Depth != 1 || v.Rounds != 0 || v.Root != first {
		t.Fatalf("an ask back: depth %d, rounds %d, root %s", v.Depth, v.Rounds, v.Root)
	}
	// A turn of the user's starts again.
	msgWait(t, "na handles the ask back", func() bool {
		m.mu.Lock()
		defer m.mu.Unlock()
		return m.find("codex:na").routineRun == msgTag+res.Message.ID
	})
	end("codex:na", "The main build.", "completed")
	msgWait(t, "na's turn ended", func() bool {
		m.mu.Lock()
		defer m.mu.Unlock()
		return m.find("codex:na").routineRun == ""
	})
	res, err = m.AgentAsk(AgentMessageRequest{Caller: "codex:na", To: "codex:nb", Text: "Anew", Ask: true})
	if err != nil {
		t.Fatal(err)
	}
	if v := res.Message; v.Depth != 0 || v.Rounds != 0 || v.Root != v.ID {
		t.Fatalf("a user's turn: %+v", v)
	}
}

// After a restart, a queued message goes out again; one a turn was handling
// is not done again: its sender is told.
func TestMessagesAfterARestart(t *testing.T) {
	m, _, sent, _ := messagePair(t)
	now := time.Now().UTC().Format(time.RFC3339Nano)
	m.store.saveMessage(AgentMessage{ID: "m-q", Kind: "ask", From: "codex:na", FromLabel: "na", To: "codex:nb", ToLabel: "nb", Text: "Queued before", Status: "queued", Created: now})
	m.store.saveMessage(AgentMessage{ID: "m-w", Kind: "ask", From: "codex:na", FromLabel: "na", To: "codex:nb", ToLabel: "nb", ToSession: "codex:nb", Text: "Half done", Status: "working", Created: now})
	m.started = time.Now().Add(time.Second)
	m.recoverMessages()
	msgWait(t, "re-sent", func() bool { return len(sent("nb")) == 1 })
	if !strings.Contains(sent("nb")[0], "Queued before") {
		t.Fatalf("re-sent %q", sent("nb")[0])
	}
	msgWait(t, "told", func() bool { return len(sent("na")) == 1 })
	if !strings.Contains(sent("na")[0], "restarted while this was being worked on") {
		t.Fatalf("sender told %q", sent("na")[0])
	}
}

// An answer whose sender's session is gone, and not an assistant's, is
// kept with the message.
func TestAnswersWithoutTheirSender(t *testing.T) {
	m, _, _, _ := messagePair(t)
	m.store.saveMessage(AgentMessage{ID: "m-x", Kind: "ask", From: "codex:gone", FromLabel: "gone", To: "codex:nb", Status: "working", Created: time.Now().UTC().Format(time.RFC3339Nano)})
	v, err := m.AgentReply("codex:nb", "m-x", "Here.")
	if err != nil {
		t.Fatal(err)
	}
	if v.ReplyStatus != "undeliverable" || v.Reply != "Here." || v.Status != "answered" {
		t.Fatalf("%+v", v)
	}
}

// A session an agent's message (or the user's "%name" one) starts is named
// after what it says, not its header.
func TestSessionsStartedByMessagesAreNamed(t *testing.T) {
	for text, want := range map[string]string{
		"[From another session: Moss: Today · message m-1 · reply expected]\n\nCheck the build\nplease": "From Moss: Today: Check the build",
		"[Reply from Mail · session ab · to your message m-2]\n\nTwo mails":                             "Answer from Mail: Two mails",
		"[From the user, sent from \"Fix login\"]\n\nRemember Friday":                                   "Fix login → Remember Friday",
		"plain": "",
	} {
		if got := messageTitleOf(text); got != want {
			t.Errorf("%q: %q", text, got)
		}
	}
}

// A request in the mailbox that cannot be made into one is answered as
// such; it never takes the workbench down. One that can is served with
// the token checked.
func TestTheMailboxAnswersEveryRequest(t *testing.T) {
	m, _ := fixture(t)
	s := &Server{Manager: m, agentToken: "tok"}
	dir := t.TempDir()
	read := func(id string) MailboxResponse {
		var r MailboxResponse
		b, err := os.ReadFile(filepath.Join(dir, id+".res"))
		if err != nil {
			t.Fatalf("%s: no answer", id)
		}
		json.Unmarshal(b, &r)
		return r
	}
	for id, req := range map[string]string{
		"bad-path":   `{"method":"POST","path":"messages/m-1 2/reply","token":"tok"}`,
		"bad-escape": `{"method":"GET","path":"messages/%zz","token":"tok"}`,
		"bad-method": `{"method":"G T","path":"targets","token":"tok"}`,
		"not-json":   `{`,
	} {
		s.answerMailbox(dir, id, []byte(req))
		if r := read(id); r.Status < 400 {
			t.Errorf("%s: %+v", id, r)
		}
	}
	s.answerMailbox(dir, "no-token", []byte(`{"method":"GET","path":"targets","token":"nope"}`))
	if r := read("no-token"); r.Status != 403 {
		t.Fatalf("without the token: %+v", r)
	}
	s.answerMailbox(dir, "ok", []byte(`{"method":"GET","path":"targets","token":"tok"}`))
	if r := read("ok"); r.Status != 200 {
		t.Fatalf("with the token: %+v", r)
	}
}
