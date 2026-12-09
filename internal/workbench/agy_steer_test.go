package workbench

import (
	"strings"
	"sync"
	"testing"
	"time"
)

// agySteerFixture is an agy engine whose prompts are answered by the test.
func agySteerFixture(t *testing.T) (m *Manager, sid string, prompts func() []map[string]any, answer func(map[string]any)) {
	t.Helper()
	store, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	var mu sync.Mutex
	var send func(map[string]any)
	var proc *fakeAgyProc
	m, err = NewManager(store, func(s Session, msg func(map[string]any), exit func(error)) (Process, error) {
		mu.Lock()
		send = msg
		mu.Unlock()
		proc = &fakeAgyProc{onInput: func(in map[string]any) {
			switch str(in["method"]) {
			case "initialize":
				msg(map[string]any{"jsonrpc": "2.0", "id": in["id"], "result": map[string]any{"protocolVersion": 1}})
			case "session/new":
				msg(map[string]any{"jsonrpc": "2.0", "id": in["id"], "result": map[string]any{"sessionId": "conv-steer"}})
			}
		}}
		return proc, nil
	}, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	s, err := m.CreateSession("agy", t.TempDir(), "", "steer")
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Send(s.ID, "run the commands"); err != nil {
		t.Fatal(err)
	}
	prompts = func() []map[string]any {
		proc.mu.Lock()
		defer proc.mu.Unlock()
		var out []map[string]any
		for _, in := range proc.inputs {
			if str(in["method"]) == "session/prompt" {
				out = append(out, in)
			}
		}
		return out
	}
	answer = func(v map[string]any) {
		mu.Lock()
		fn := send
		mu.Unlock()
		fn(v)
	}
	return m, "agy:conv-steer", prompts, answer
}

func agyEnd(id any, usage map[string]any) map[string]any {
	res := map[string]any{"stopReason": "end_turn"}
	if usage != nil {
		res["usage"] = usage
	}
	return map[string]any{"jsonrpc": "2.0", "id": id, "result": res}
}

func agyTurn(m *Manager, id string) (turn bool, status string, queue []queued) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r := m.find(id)
	if r == nil {
		return false, "", nil
	}
	return r.turn, r.session.Status, append([]queued{}, r.queue...)
}

func agyWait(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatal("timed out waiting for " + what)
}

// A message sent while agy works goes in as another session/prompt; the
// first prompt's early end_turn does not end the turn, the steer's does,
// and a late answer to no prompt of the turn changes nothing.
func TestAgySteerIntoRunningTurn(t *testing.T) {
	m, sid, prompts, answer := agySteerFixture(t)
	agyWait(t, "the first prompt", func() bool { return len(prompts()) == 1 })
	res, err := m.Steer(sid, "stop and say BANANA")
	if err != nil || !res.Steered {
		t.Fatalf("steer: %+v %v", res, err)
	}
	ps := prompts()
	if len(ps) != 2 || !strings.Contains(str(obj(asList(obj(ps[1]["params"])["prompt"])[0])["text"]), "BANANA") {
		t.Fatalf("prompts: %+v", ps)
	}
	if u := eventsOf(m, sid, "user"); len(u) != 2 || u[1]["steered"] != true {
		t.Fatalf("user events: %+v", u)
	}
	first, second := ps[0]["id"], ps[1]["id"]

	answer(agyEnd(first, map[string]any{"inputTokens": float64(100), "outputTokens": float64(10)}))
	if turn, _, _ := agyTurn(m, sid); !turn {
		t.Fatal("the first prompt's early end_turn ended the turn")
	}
	answer(agyEnd(second, map[string]any{"inputTokens": float64(50), "outputTokens": float64(5)}))
	agyWait(t, "the turn to end", func() bool { turn, status, _ := agyTurn(m, sid); return !turn && status == "idle" })
	if tel := m.Telemetry(sid); tel.Total["input_tokens"] != float64(150) || tel.Total["output_tokens"] != float64(15) {
		t.Fatalf("usage of both prompts: %+v", tel.Total)
	}

	// A new turn; a late answer to the old one's prompt is ignored.
	if err := m.Send(sid, "again"); err != nil {
		t.Fatal(err)
	}
	agyWait(t, "the third prompt", func() bool { return len(prompts()) == 3 })
	answer(agyEnd(first, nil))
	if turn, _, _ := agyTurn(m, sid); !turn {
		t.Fatal("a late answer ended the new turn")
	}
	answer(agyEnd(prompts()[2]["id"], nil))
	agyWait(t, "the new turn to end", func() bool { turn, _, _ := agyTurn(m, sid); return !turn })
}

// A steer agy refuses goes back to the front of the queue, its message is
// taken back from the page, and the turn it was sent into goes on.
func TestAgySteerRefusedGoesBackToTheQueue(t *testing.T) {
	m, sid, prompts, answer := agySteerFixture(t)
	agyWait(t, "the first prompt", func() bool { return len(prompts()) == 1 })
	if res, err := m.Steer(sid, "change course"); err != nil || !res.Steered {
		t.Fatalf("steer: %+v %v", res, err)
	}
	ps := prompts()
	answer(map[string]any{"jsonrpc": "2.0", "id": ps[1]["id"], "error": map[string]any{"code": -32603, "message": "busy"}})
	turn, _, queue := agyTurn(m, sid)
	if !turn || len(queue) != 1 || queue[0].Text != "change course" {
		t.Fatalf("after refusal: turn %v queue %+v", turn, queue)
	}
	if r := eventsOf(m, sid, "retract"); len(r) != 1 || r[0]["text"] != "change course" {
		t.Fatalf("retract: %+v", r)
	}
	// The turn ends; the queued message goes out as the next turn.
	answer(agyEnd(ps[0]["id"], nil))
	agyWait(t, "the queued message to be sent", func() bool { return len(prompts()) == 3 })
	if !strings.Contains(str(obj(asList(obj(prompts()[2]["params"])["prompt"])[0])["text"]), "change course") {
		t.Fatalf("queued prompt: %+v", prompts()[2])
	}
}

// While a permission request waits, a message is queued, not steered (agy
// refuses a prompt then).
func TestAgySteerWaitsForPendingRequest(t *testing.T) {
	m, sid, prompts, answer := agySteerFixture(t)
	agyWait(t, "the first prompt", func() bool { return len(prompts()) == 1 })
	answer(map[string]any{"jsonrpc": "2.0", "id": "perm-1", "method": "session/request_permission", "params": map[string]any{"sessionId": "conv-steer", "toolCall": map[string]any{"toolCallId": "tc-1", "title": "ls"}, "options": []any{}}})
	agyWait(t, "the request", func() bool { _, status, _ := agyTurn(m, sid); return status == "waiting" })
	res, err := m.Steer(sid, "later")
	if err != nil || !res.Queued || res.Steered {
		t.Fatalf("steer while waiting: %+v %v", res, err)
	}
	if len(prompts()) != 1 {
		t.Fatalf("a prompt went out while a request waited: %d", len(prompts()))
	}
}

// Interrupted, both prompts answer cancelled: the turn ends once, failed.
func TestAgySteerInterruptEndsOnce(t *testing.T) {
	m, sid, prompts, answer := agySteerFixture(t)
	agyWait(t, "the first prompt", func() bool { return len(prompts()) == 1 })
	if _, err := m.Steer(sid, "more"); err != nil {
		t.Fatal(err)
	}
	ps := prompts()
	cancelled := func(id any) map[string]any {
		return map[string]any{"jsonrpc": "2.0", "id": id, "result": map[string]any{"stopReason": "cancelled"}}
	}
	answer(cancelled(ps[0]["id"]))
	if turn, _, _ := agyTurn(m, sid); !turn {
		t.Fatal("ended on the first prompt's answer")
	}
	answer(cancelled(ps[1]["id"]))
	agyWait(t, "the turn to end", func() bool { turn, _, _ := agyTurn(m, sid); return !turn })
	answer(cancelled(ps[1]["id"]))
	if turn, _, _ := agyTurn(m, sid); turn {
		t.Fatal("a repeated answer started a turn")
	}
}

// A late answer after the turn ended does not end it again: the queued
// message goes out once.
func TestAgyLateAnswerDoesNotSendQueuedTwice(t *testing.T) {
	m, sid, prompts, answer := agySteerFixture(t)
	agyWait(t, "the first prompt", func() bool { return len(prompts()) == 1 })
	if _, err := m.Steer(sid, "more"); err != nil {
		t.Fatal(err)
	}
	if queued, err := m.EnqueueWith(sid, "next", nil); err != nil || !queued {
		t.Fatalf("enqueue: %v %v", queued, err)
	}
	ps := prompts()
	answer(agyEnd(ps[1]["id"], nil))
	agyWait(t, "the queued message", func() bool { return len(prompts()) == 3 })
	answer(agyEnd(ps[0]["id"], nil))
	answer(agyEnd(ps[1]["id"], nil))
	time.Sleep(100 * time.Millisecond)
	if n := len(prompts()); n != 3 {
		t.Fatalf("prompts after late answers: %d", n)
	}
	if turn, _, queue := agyTurn(m, sid); !turn || len(queue) != 0 {
		t.Fatalf("the queued message's turn: %v %+v", turn, queue)
	}
	// Nothing runs now: a late failed answer is not a turn's end.
	answer(agyEnd(prompts()[2]["id"], nil))
	agyWait(t, "the last turn to end", func() bool { turn, status, _ := agyTurn(m, sid); return !turn && status == "idle" })
	before := len(eventsOf(m, sid, "error"))
	answer(map[string]any{"jsonrpc": "2.0", "id": ps[0]["id"], "error": map[string]any{"code": -1, "message": "late"}})
	time.Sleep(100 * time.Millisecond)
	if n := len(eventsOf(m, sid, "error")); n != before {
		t.Fatalf("a late answer was shown as the turn's error: %d -> %d", before, n)
	}
}
