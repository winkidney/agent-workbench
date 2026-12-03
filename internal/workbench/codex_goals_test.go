package workbench

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func goalRecord(at, objective, status string, created, tokens int) string {
	return fmt.Sprintf(`{"timestamp":%q,"type":"event_msg","payload":{"type":"thread_goal_updated","threadId":"t","goal":{"threadId":"t","objective":%q,"status":%q,"tokensUsed":%d,"createdAt":%d}}}`+"\n", at, objective, status, tokens, created)
}

func TestGoalScanKeepsChangesOnly(t *testing.T) {
	g := &goalScan{}
	for _, line := range []string{
		goalRecord("2026-12-02T16:19:37.290Z", "Build a tactics game", "active", 100, 0),
		// Progress only: no change.
		goalRecord("2026-12-02T16:20:00.000Z", "Build a tactics game", "active", 100, 500),
		`{"timestamp":"2026-12-02T16:20:01.000Z","type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"thread_goal_updated"}]}}` + "\n",
		goalRecord("2026-12-02T16:20:29.242Z", "Build a tactics game in 3D", "active", 100, 600),
		goalRecord("2026-12-02T16:30:00.000Z", "Build a tactics game in 3D", "paused", 100, 700),
		goalRecord("2026-12-02T16:31:00.000Z", "Build a tactics game in 3D", "active", 100, 700),
		goalRecord("2026-12-02T20:20:05.053Z", "Add five enemy groups", "active", 200, 0),
	} {
		if goalLine([]byte(line)) {
			g.add([]byte(line))
		}
	}
	got := []string{}
	for _, c := range g.Changes {
		got = append(got, c.Text)
	}
	want := []string{"Goal set: Build a tactics game", "Goal updated: Build a tactics game in 3D", "Goal paused", "Goal resumed.", "Goal set: Add five enemy groups"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("changes %q", got)
	}
}

// A Codex session's goal changes come from its rollout, read again only
// where it grew.
func TestCodexGoalChangesReadWhatWasAppended(t *testing.T) {
	m, _ := fixture(t)
	home := t.TempDir()
	m.catalog.CodexHome = home
	path := filepath.Join(home, "sessions", "2026", "12", "02", "rollout-x.jsonl")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(s string) {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if _, err := f.WriteString(s); err != nil {
			t.Fatal(err)
		}
	}
	id := "codex:x"
	m.catalog.mu.Lock()
	if m.catalog.paths == nil {
		m.catalog.paths = map[string]string{}
	}
	m.catalog.paths[id] = path
	m.catalog.mu.Unlock()

	write(goalRecord("2026-12-02T16:19:37.290Z", "Build it", "active", 100, 0))
	if c := m.codexGoalChanges(id); len(c) != 1 || c[0].Text != "Goal set: Build it" {
		t.Fatalf("first read: %+v", c)
	}
	// A line still being written waits for its newline.
	write(goalRecord("2026-12-02T16:20:29.242Z", "Build it well", "active", 100, 10))
	partial := goalRecord("2026-12-02T16:21:00.000Z", "Build it better", "active", 100, 20)
	write(partial[:40])
	if c := m.codexGoalChanges(id); len(c) != 2 || c[1].Text != "Goal updated: Build it well" {
		t.Fatalf("appended: %+v", c)
	}
	write(partial[40:])
	if c := m.codexGoalChanges(id); len(c) != 3 || c[2].Text != "Goal updated: Build it better" {
		t.Fatalf("completed line: %+v", c)
	}
	var g goalScan
	if !m.store.cacheGet("codex_goals:"+id, &g) || g.Path != path || g.Offset == 0 {
		t.Fatalf("cached scan: %+v", g)
	}
}

func itemEvent(id string, startedMs int64) Event {
	b, _ := json.Marshal(map[string]any{"method": "item/completed", "history": true, "params": map[string]any{"item": map[string]any{"id": id, "startedAtMs": startedMs}}})
	return Event{Session: "codex:x", Kind: "native", Data: b}
}

func eventNames(events []Event) []string {
	out := []string{}
	for _, e := range events {
		var v struct {
			Text   string `json:"text"`
			ID     string `json:"id"`
			Params struct {
				Item struct {
					ID string `json:"id"`
				} `json:"item"`
			} `json:"params"`
		}
		_ = json.Unmarshal(e.Data, &v)
		if e.Kind == "notice" {
			out = append(out, v.Text+"@"+v.ID)
		} else {
			out = append(out, v.Params.Item.ID)
		}
	}
	return out
}

func TestGoalChangesGoIntoHistoryByTime(t *testing.T) {
	// 2026-12-02T20:20:05.053Z = 1796242805053 ms.
	changes := []goalChange{
		{At: "2026-12-02T20:20:00.000Z", Text: "Goal set: Old"},
		{At: "2026-12-02T20:20:05.053Z", Text: "Goal set: New"},
		{At: "2026-12-02T20:22:38.080Z", Text: "Goal updated: Newer"},
	}
	page := []Event{itemEvent("a", 1796242805060), itemEvent("b", 1796242900000), itemEvent("c", 1796243000000)}
	// A page with older pages holds the changes from its first item on.
	got := strings.Join(eventNames(withGoalChanges(page, changes, false, "codex:x")), ",")
	if got != "a,b,Goal updated: Newer@goal:2026-12-02T20:22:38.080Z,c" {
		t.Fatalf("newer page: %s", got)
	}
	// The oldest page holds them all, before the items that started after.
	got = strings.Join(eventNames(withGoalChanges(page, changes, true, "codex:x")), ",")
	if got != "Goal set: Old@goal:2026-12-02T20:20:00.000Z,Goal set: New@goal:2026-12-02T20:20:05.053Z,a,b,Goal updated: Newer@goal:2026-12-02T20:22:38.080Z,c" {
		t.Fatalf("oldest page: %s", got)
	}
	// After the last item: at the end.
	late := []goalChange{{At: "2026-12-02T21:00:00.000Z", Text: "Goal updated: Later"}}
	if got := eventNames(withGoalChanges(page, late, false, "codex:x")); got[len(got)-1] != "Goal updated: Later@goal:2026-12-02T21:00:00.000Z" {
		t.Fatalf("late change: %v", got)
	}
	if out := withGoalChanges(page, nil, false, "codex:x"); len(out) != len(page) {
		t.Fatal("no changes added events")
	}
}
