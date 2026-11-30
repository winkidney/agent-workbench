package workbench

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// responder answers every app-server request of a method with the latest
// result given for it, each request once.
func responder(t *testing.T, m *Manager, p *fakeProcess, r *runtime) func(method string, result map[string]any) {
	t.Helper()
	var mu sync.Mutex
	results := map[string]map[string]any{}
	answered := map[any]bool{}
	done := make(chan struct{})
	t.Cleanup(func() { close(done) })
	go func() {
		for {
			select {
			case <-done:
				return
			case <-time.After(2 * time.Millisecond):
			}
			p.mu.Lock()
			var todo []map[string]any
			for _, in := range p.in {
				mu.Lock()
				_, known := results[str(in["method"])]
				mu.Unlock()
				if in["id"] != nil && known && !answered[in["id"]] {
					answered[in["id"]] = true
					todo = append(todo, in)
				}
			}
			p.mu.Unlock()
			for _, in := range todo {
				mu.Lock()
				result := results[str(in["method"])]
				mu.Unlock()
				m.receive(r.session.ID, r.generation, map[string]any{"id": in["id"], "result": result})
			}
		}
	}()
	return func(method string, result map[string]any) {
		mu.Lock()
		results[method] = result
		mu.Unlock()
	}
}

func waitUntil(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s", what)
}

func threadGoal(objective, status string) map[string]any {
	return map[string]any{"threadId": "th", "objective": objective, "status": status, "tokensUsed": 1200.0, "timeUsedSeconds": 75.0, "createdAt": 1.0, "updatedAt": 2.0}
}

func TestCodexGoalSubcommandsAndUpdates(t *testing.T) {
	m, p, r, _ := codexReady(t)
	id := r.session.ID
	respond := responder(t, m, p, r)

	// The goal is read when the engine starts.
	respond("thread/goal/get", map[string]any{"goal": threadGoal("ship it", "active")})
	waitUntil(t, "goal on start", func() bool { g := m.Telemetry(id).Goal; return g != nil && g.Status == "active" })
	if got := len(notices(t, m, id)); got != 0 {
		t.Fatalf("reading the goal on start is silent: %d notices", got)
	}

	setParams := func() map[string]any { return obj(sentMethod(p, "thread/goal/set")["params"]) }
	respond("thread/goal/set", map[string]any{"goal": threadGoal("ship it", "paused")})
	if err := runCmd(m, id, "goal", "pause"); err != nil {
		t.Fatal(err)
	}
	if params := setParams(); params["status"] != "paused" || params["objective"] != nil || params["origin"] != "user" {
		t.Fatalf("/goal pause: %v", params)
	}
	if g := m.Telemetry(id).Goal; g == nil || g.Status != "paused" {
		t.Fatalf("paused goal: %+v", g)
	}

	respond("thread/goal/set", map[string]any{"goal": threadGoal("ship it", "active")})
	if err := runCmd(m, id, "goal", "Resume"); err != nil {
		t.Fatal(err)
	}
	if params := setParams(); params["status"] != "active" {
		t.Fatalf("/goal resume: %v", params)
	}
	if err := runCmd(m, id, "goal", "edit ship it today"); err != nil {
		t.Fatal(err)
	}
	if params := setParams(); params["objective"] != "ship it today" || params["status"] != nil {
		t.Fatalf("/goal edit: %v", params)
	}
	if err := runCmd(m, id, "goal", "edit"); err == nil {
		t.Fatal("/goal edit without text should be refused")
	}
	// A subcommand word followed by text is an objective. A new objective
	// replaces the goal: cleared, then set active.
	respond("thread/goal/clear", map[string]any{})
	if err := runCmd(m, id, "goal", "pause the deploy until Friday"); err != nil {
		t.Fatal(err)
	}
	if params := setParams(); params["objective"] != "pause the deploy until Friday" || params["status"] != "active" {
		t.Fatalf("objective: %v", params)
	}
	p.mu.Lock()
	order := []string{}
	for _, in := range p.in {
		if m := str(in["method"]); strings.HasPrefix(m, "thread/goal/") && m != "thread/goal/get" {
			order = append(order, m)
		}
	}
	p.mu.Unlock()
	if strings.Join(order[len(order)-2:], " ") != "thread/goal/clear thread/goal/set" {
		t.Fatalf("replace order: %v", order)
	}
	if err := runCmd(m, id, "goal", ""); err != nil {
		t.Fatal(err)
	}
	got := notices(t, m, id)
	panel := got[len(got)-1]
	for _, want := range []string{"Goal: ship it", "Status: active", "Time used: 1m 15s", "Tokens used: 1.2k", "Commands: /goal edit, /goal pause, /goal clear"} {
		if !strings.Contains(panel, want) {
			t.Fatalf("panel %q lacks %q", panel, want)
		}
	}

	// Codex reports the end it reached; the page gets a notice.
	m.receive(id, r.generation, map[string]any{"method": "thread/goal/updated", "params": map[string]any{"threadId": "th", "goal": threadGoal("ship it", "complete")}})
	got = notices(t, m, id)
	if last := got[len(got)-1]; last != "Goal achieved · 1m 15s · 1.2k tokens" {
		t.Fatalf("achieved notice: %q", last)
	}
	m.receive(id, r.generation, map[string]any{"method": "thread/goal/cleared", "params": map[string]any{"threadId": "th"}})
	if g := m.Telemetry(id).Goal; g != nil {
		t.Fatalf("cleared goal: %+v", g)
	}
}

func TestCodexTurnsStartedByCodexRun(t *testing.T) {
	m, p, r, _ := codexReady(t)
	id := r.session.ID
	respond := responder(t, m, p, r)
	respond("thread/goal/get", map[string]any{"goal": threadGoal("ship it", "active")})
	waitUntil(t, "goal", func() bool { return m.Telemetry(id).Goal != nil })

	// No turn/start from the page: Codex pursues the goal on its own.
	m.receive(id, r.generation, map[string]any{"method": "turn/started", "params": map[string]any{"turn": map[string]any{"id": "g1"}}})
	m.mu.Lock()
	running, status, turnID := r.turn, r.session.Status, r.turnID
	m.mu.Unlock()
	if !running || status != "running" || turnID != "g1" {
		t.Fatalf("goal turn: %v %s %s", running, status, turnID)
	}
	// A message sent now joins the running turn.
	respond("turn/steer", map[string]any{"turnId": "g1"})
	if _, err := m.Steer(id, "also update the docs"); err != nil {
		t.Fatal(err)
	}
	if steer := obj(sentMethod(p, "turn/steer")["params"]); steer["expectedTurnId"] != "g1" {
		t.Fatalf("steer: %v", steer)
	}
	m.receive(id, r.generation, map[string]any{"method": "turn/completed", "params": map[string]any{"turn": map[string]any{"id": "g1", "status": "completed"}}})
	m.mu.Lock()
	running, status = r.turn, r.session.Status
	// Between its turns an active goal keeps the engine awake.
	r.last = time.Now().Add(-time.Hour)
	m.mu.Unlock()
	if running || status != "idle" {
		t.Fatalf("after the goal turn: %v %s", running, status)
	}
	m.Sweep()
	m.mu.Lock()
	awake := r.proc != nil
	m.setGoal(r, &Goal{Objective: "ship it", Status: "paused"})
	r.last = time.Now().Add(-time.Hour)
	m.mu.Unlock()
	if !awake {
		t.Fatal("an engine pursuing a goal was put to sleep")
	}
	m.Sweep()
	m.mu.Lock()
	awake = r.proc != nil
	m.mu.Unlock()
	if awake {
		t.Fatal("a paused goal should not keep the engine awake")
	}
}

func TestClaudeGoalFromJSONL(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.jsonl")
	write := func(lines ...string) {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		for _, l := range lines {
			_, _ = f.WriteString(l + "\n")
		}
	}
	scan := &claudeGoalScan{path: path}
	read := func() *Goal {
		t.Helper()
		if _, err := scan.read(); err != nil {
			t.Fatal(err)
		}
		return scan.goal
	}
	write(
		`{"type":"user","message":{"role":"user","content":"hi"}}`,
		`{"type":"attachment","timestamp":"t1","attachment":{"type":"goal_status","met":false,"sentinel":true,"condition":"tests pass"}}`,
	)
	if g := read(); g == nil || g.Objective != "tests pass" || g.Status != "active" || g.Checks != 0 {
		t.Fatalf("set: %+v", g)
	}
	write(
		`{"type":"attachment","timestamp":"t2","attachment":{"type":"goal_status","met":false,"condition":"tests pass","reason":"2 failing"}}`,
		`{"type":"attachment","timestamp":"t3","attachment":{"type":"goal_status","met":false,"condition":"tests pass","reason":"1 failing"}}`,
	)
	if g := read(); g.Status != "active" || g.Checks != 2 || g.LastReason != "1 failing" {
		t.Fatalf("not met: %+v", g)
	}
	// A line still being written waits for its end.
	met := `{"type":"attachment","timestamp":"t4","attachment":{"type":"goal_status","met":true,"condition":"tests pass","iterations":3,"durationMs":125000,"tokens":42000}}`
	f, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
	_, _ = f.WriteString(met[:40])
	_ = f.Close()
	if g := read(); g.Status != "active" {
		t.Fatalf("partial line: %+v", g)
	}
	write(met[40:])
	if g := read(); g.Status != "met" || g.Checks != 3 || g.Seconds != 125 || g.TokensUsed != 42000 {
		t.Fatalf("met: %+v", g)
	}
	if got := goalNotice(&Goal{Objective: "tests pass", Status: "active"}, scan.goal); got != "Goal met · 3 checks · 2m 5s · 42k tokens" {
		t.Fatalf("met notice: %q", got)
	}
	write(`{"type":"attachment","timestamp":"t5","attachment":{"type":"goal_status","met":false,"sentinel":true,"condition":"ship"}}`,
		`{"type":"attachment","timestamp":"t6","attachment":{"type":"goal_status","met":true,"sentinel":true,"condition":"ship"}}`)
	if g := read(); g != nil {
		t.Fatalf("cleared: %+v", g)
	}
	write(`{"type":"attachment","timestamp":"t7","attachment":{"type":"goal_status","met":false,"failed":true,"condition":"ship","reason":"no access"}}`)
	if g := read(); g.Status != "failed" || g.LastReason != "no access" {
		t.Fatalf("failed: %+v", g)
	}
	// Read from the start again after the file was replaced.
	_ = os.WriteFile(path, []byte(`{"type":"attachment","timestamp":"t1","attachment":{"type":"goal_status","met":false,"sentinel":true,"condition":"x"}}`+"\n"), 0o600)
	if g := read(); g == nil || g.Objective != "x" {
		t.Fatalf("rescan: %+v", g)
	}
}

func TestClaudeGoalCommandHint(t *testing.T) {
	cat := buildCatalog("claude", metadata{Commands: []any{map[string]any{"name": "goal", "description": "Set a goal"}}})
	for _, c := range cat.Commands {
		if c.Name == "goal" && c.ArgumentHint == "[<condition> | clear]" {
			return
		}
	}
	t.Fatalf("goal hint: %+v", cat.Commands)
}

func TestGoalFormatting(t *testing.T) {
	for in, want := range map[float64]string{0: "0s", 59: "59s", 60: "1m", 75: "1m 15s", 3600: "1h", 3725: "1h 2m"} {
		if got := shortDuration(in); got != want {
			t.Errorf("shortDuration(%v) = %q, want %q", in, got, want)
		}
	}
	for in, want := range map[float64]string{12: "12", 1000: "1k", 1260: "1.3k", 2_500_000: "2.5M"} {
		if got := compactTokens(in); got != want {
			t.Errorf("compactTokens(%v) = %q, want %q", in, got, want)
		}
	}
}

// The mode chosen on the page reaches the Codex thread at once: Codex runs a
// goal in the thread's own mode and holds it in Plan mode. Leaving Plan mode
// starts a goal that waited; a task sent with "/default" does not need it.
func TestCodexModeChangesReachTheThread(t *testing.T) {
	m, p, r, _ := codexReady(t)
	id := r.session.ID
	respond := responder(t, m, p, r)
	respond("thread/settings/update", map[string]any{})
	respond("thread/goal/set", map[string]any{"goal": threadGoal("ship it", "active")})
	// The engine read the thread's goal when it started: none yet.
	m.receive(id, r.generation, map[string]any{"id": "goal", "result": map[string]any{}})
	count := func(method string) int {
		p.mu.Lock()
		defer p.mu.Unlock()
		n := 0
		for _, in := range p.in {
			if in["method"] == method {
				n++
			}
		}
		return n
	}
	// Codex reports the thread's settings after each change.
	inMode := func(mode string) {
		m.receive(id, r.generation, map[string]any{"method": "thread/settings/updated", "params": map[string]any{"threadId": "th", "threadSettings": map[string]any{"collaborationMode": map[string]any{"mode": mode}}}})
	}

	if err := m.SetOptions(id, Options{Mode: "plan"}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "plan sent", func() bool { return count("thread/settings/update") == 1 })
	update := obj(sentMethod(p, "thread/settings/update")["params"])
	if update["threadId"] != "th" || obj(update["collaborationMode"])["mode"] != "plan" {
		t.Fatalf("settings: %v", update)
	}
	inMode("plan")

	// A goal set in Plan mode: the settings go first, and the page says why
	// nothing starts.
	if err := runCmd(m, id, "goal", "ship it"); err != nil {
		t.Fatal(err)
	}
	p.mu.Lock()
	order := []string{}
	for _, in := range p.in {
		if m := str(in["method"]); m == "thread/settings/update" || m == "thread/goal/set" {
			order = append(order, m)
		}
	}
	p.mu.Unlock()
	if strings.Join(order[len(order)-2:], " ") != "thread/settings/update thread/goal/set" {
		t.Fatalf("order: %v", order)
	}
	got := notices(t, m, id)
	if !strings.Contains(got[len(got)-1], "does not pursue a goal in Plan mode") {
		t.Fatalf("notice: %q", got[len(got)-1])
	}

	// Default chosen while the goal waits: Codex is asked to pursue it.
	sets := count("thread/goal/set")
	if err := m.SetOptions(id, Options{Mode: "default"}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "goal resumed", func() bool { return count("thread/goal/set") == sets+1 })
	if params := obj(sentMethod(p, "thread/goal/set")["params"]); params["status"] != "active" || params["objective"] != nil {
		t.Fatalf("resume: %v", params)
	}
	waitUntil(t, "notice", func() bool {
		got := notices(t, m, id)
		return got[len(got)-1] == "Out of Plan mode: Codex is pursuing the goal."
	})
	inMode("default")

	// Not while a turn runs, and not for "/default <task>": the task's turn
	// comes first and Codex goes on with the goal after it.
	for _, busy := range []bool{true, false} {
		before := count("thread/settings/update")
		if err := m.SetOptions(id, Options{Mode: "plan"}); err != nil {
			t.Fatal(err)
		}
		waitUntil(t, "plan again", func() bool { return count("thread/settings/update") == before+1 })
		inMode("plan")
		updates, sets := count("thread/settings/update"), count("thread/goal/set")
		if busy {
			m.mu.Lock()
			r.turn = true
			m.mu.Unlock()
			if err := m.SetOptions(id, Options{Mode: "default"}); err != nil {
				t.Fatal(err)
			}
		} else if _, err := m.RunCommand(id, "default", "go on"); err != nil {
			t.Fatal(err)
		}
		waitUntil(t, "default sent", func() bool { return count("thread/settings/update") == updates+1 })
		syncsDone(r)
		if count("thread/goal/set") != sets {
			t.Fatalf("busy=%v: the goal was resumed", busy)
		}
		m.receive(id, r.generation, map[string]any{"method": "turn/completed", "params": map[string]any{"turn": map[string]any{"status": "completed"}}})
		inMode("default")
	}
}

// A CLI that cannot take the settings now still gets the goal; the mode
// goes with the next turn.
func TestCodexGoalWithoutSettingsUpdate(t *testing.T) {
	m, p, r, _ := codexReady(t)
	id := r.session.ID
	m.store.setting("options:"+id, Options{Mode: "default"})
	respond := responder(t, m, p, r)
	respond("thread/goal/set", map[string]any{"goal": threadGoal("ship it", "active")})
	go func() {
		for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
			if in := sentMethod(p, "thread/settings/update"); in != nil {
				m.receive(id, r.generation, map[string]any{"id": in["id"], "error": map[string]any{"message": "unknown method"}})
				return
			}
		}
	}()
	if err := runCmd(m, id, "goal", "ship it"); err != nil {
		t.Fatal(err)
	}
	if got := notices(t, m, id); got[len(got)-1] != "Goal set: ship it" {
		t.Fatalf("notice: %q", got)
	}
	if r.session.Status == "error" {
		t.Fatal("a refused settings update marked the session as failed")
	}
}

// syncsDone waits for the settings syncs under way (codexApplyOptions).
func syncsDone(r *runtime) {
	r.syncMu.Lock()
	r.syncMu.Unlock()
}

// Woken with the thread in Plan mode while Default was chosen as it slept,
// the engine gets Default, and the goal that waited in Plan mode starts.
func TestCodexWakeAppliesTheChosenMode(t *testing.T) {
	m, p := fixture(t)
	s, _ := m.Create("codex", t.TempDir(), "wake")
	m.store.setting("options:"+s.ID, Options{Mode: "default"})
	_ = m.Start(s.ID)
	r := m.sessions[s.ID]
	respond := responder(t, m, p, r)
	respond("thread/settings/update", map[string]any{})
	respond("thread/goal/set", map[string]any{"goal": threadGoal("ship it", "active")})
	m.receive(s.ID, r.generation, map[string]any{"id": "init", "result": map[string]any{}})
	m.receive(s.ID, r.generation, map[string]any{"id": "thread", "result": map[string]any{"thread": map[string]any{"id": "th"}, "collaborationMode": map[string]any{"mode": "plan"}}})
	m.mu.Lock()
	id := r.session.ID
	m.mu.Unlock()
	waitUntil(t, "mode sent", func() bool { return sentMethod(p, "thread/settings/update") != nil })
	if mode := obj(obj(sentMethod(p, "thread/settings/update")["params"])["collaborationMode"])["mode"]; mode != "default" {
		t.Fatalf("mode %v", mode)
	}
	// The goal is read after the thread is ready.
	m.receive(id, r.generation, map[string]any{"id": "goal", "result": map[string]any{"goal": threadGoal("ship it", "active")}})
	waitUntil(t, "goal resumed", func() bool { return sentMethod(p, "thread/goal/set") != nil })
	if params := obj(sentMethod(p, "thread/goal/set")["params"]); params["status"] != "active" || params["objective"] != nil {
		t.Fatalf("resume: %v", params)
	}
}

// "/goal resume" in Plan mode says why nothing starts.
func TestCodexGoalResumeInPlanMode(t *testing.T) {
	m, p, r, _ := codexReady(t)
	id := r.session.ID
	m.store.setting("options:"+id, Options{Mode: "plan"})
	respond := responder(t, m, p, r)
	respond("thread/settings/update", map[string]any{})
	respond("thread/goal/get", map[string]any{"goal": threadGoal("ship it", "paused")})
	respond("thread/goal/set", map[string]any{"goal": threadGoal("ship it", "active")})
	if err := runCmd(m, id, "goal", "resume"); err != nil {
		t.Fatal(err)
	}
	if got := notices(t, m, id); got[len(got)-1] != "Goal resumed."+planHold("plan") {
		t.Fatalf("notice: %q", got)
	}
}
