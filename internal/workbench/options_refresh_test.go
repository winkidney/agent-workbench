package workbench

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// fakeProbes answers capability reads with the models given for each agent
// and counts them.
type fakeProbes struct {
	mu     sync.Mutex
	models map[string]string
	n      atomic.Int32
	fail   bool
}

func (f *fakeProbes) probe(agent, cwd string, usageOnly bool) metadata {
	f.n.Add(1)
	f.mu.Lock()
	defer f.mu.Unlock()
	v := metadata{Models: []any{map[string]any{"id": f.models[agent]}}, Updated: time.Now().UTC().Format(time.RFC3339), at: time.Now()}
	if usageOnly {
		v.Usage = map[string]any{"used": 1}
	}
	if f.fail {
		v.Models, v.Error = []any{}, "offline"
	}
	return v
}

func capabilityEvents(t *testing.T, m *Manager) int {
	t.Helper()
	var n int
	if err := m.store.db.QueryRow(`SELECT count(*) FROM events WHERE kind='capabilities'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func modelOf(v metadata) string {
	if len(v.Models) == 0 {
		return ""
	}
	return str(obj(v.Models[0])["id"])
}

// Capabilities are read once, then served from the store, even by a
// restarted workbench; a place not asked about yet gets the agent's latest
// answer while its own is read.
func TestCapabilitiesAreKeptAndBorrowed(t *testing.T) {
	m, _ := fixture(t)
	f := &fakeProbes{models: map[string]string{"agy": "gemini-a"}}
	m.probeMeta = f.probe
	a, b := t.TempDir(), t.TempDir()
	if v := m.Metadata("agy", a); modelOf(v) != "gemini-a" || v.Stale || f.n.Load() != 1 {
		t.Fatalf("first read: %+v probes=%d", v, f.n.Load())
	}
	m.Metadata("agy", a)
	if f.n.Load() != 1 {
		t.Fatalf("cached read probed again: %d", f.n.Load())
	}
	// Restarted: a new manager on the same store.
	m2, err := NewManager(m.store, m.launch, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	m2.probeMeta = f.probe
	if v := m2.Metadata("agy", a); modelOf(v) != "gemini-a" || f.n.Load() != 1 {
		t.Fatalf("after restart: %+v probes=%d", v, f.n.Load())
	}
	// Another folder: the agent's answer at once, its own in the background.
	f.mu.Lock()
	f.models["agy"] = "gemini-b"
	f.mu.Unlock()
	if v := m2.Metadata("agy", b); modelOf(v) != "gemini-a" || !v.Stale {
		t.Fatalf("borrowed: %+v", v)
	}
	deadline := time.Now().Add(3 * time.Second)
	for modelOf(m2.Metadata("agy", b)) != "gemini-b" {
		if time.Now().After(deadline) {
			t.Fatal("the folder's own capabilities never arrived")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if capabilityEvents(t, m2) == 0 {
		t.Fatal("the pages were not told")
	}
	// A directory still being typed borrows too, but is never read.
	probes := f.n.Load()
	if v := m2.Metadata("agy", b+"/not-ye"); modelOf(v) == "" || !v.Stale {
		t.Fatalf("typed: %+v", v)
	}
	time.Sleep(50 * time.Millisecond)
	if f.n.Load() != probes {
		t.Fatalf("a missing directory was probed: %d", f.n.Load()-probes)
	}
	// Quotas are not part of capabilities, and are read on their own.
	if v := m2.readMetadata("agy", a, false, true); v.Usage == nil {
		t.Fatalf("usage: %+v", v)
	}
}

// The scheduled refresh reads every kept place again, tells the pages only
// of changes, and keeps the last good answer when the CLI fails.
func TestRefreshOptionsReadsEveryPlace(t *testing.T) {
	m, _ := fixture(t)
	f := &fakeProbes{models: map[string]string{"agy": "gemini-a", "codex": "gpt-a"}}
	m.probeMeta = f.probe
	a, b := t.TempDir(), t.TempDir()
	m.Metadata("agy", a)
	m.Metadata("codex", b)
	before := capabilityEvents(t, m)
	probes := f.n.Load()
	m.RefreshOptions(context.Background())
	if got := f.n.Load() - probes; got != 2 {
		t.Fatalf("refresh probed %d places", got)
	}
	if capabilityEvents(t, m) != before {
		t.Fatal("an unchanged refresh told the pages")
	}
	f.mu.Lock()
	f.models["codex"] = "gpt-b"
	f.mu.Unlock()
	m.RefreshOptions(context.Background())
	if modelOf(m.Metadata("codex", b)) != "gpt-b" || capabilityEvents(t, m) != before+1 {
		t.Fatalf("changed refresh: %+v events=%d", m.Metadata("codex", b), capabilityEvents(t, m))
	}
	f.mu.Lock()
	f.fail = true
	f.mu.Unlock()
	m.RefreshOptions(context.Background())
	if v := m.Metadata("codex", b); modelOf(v) != "gpt-b" || v.Error != "" {
		t.Fatalf("a failed refresh lost the last answer: %+v", v)
	}
	if st := m.OptionsRefreshState(); st.LastRefreshed == "" || st.Refreshing {
		t.Fatalf("state: %+v", st)
	}
}

func TestOptionsRefreshInterval(t *testing.T) {
	m, _ := fixture(t)
	if got := m.OptionsRefreshState().IntervalMinutes; got != 30 {
		t.Fatalf("default interval %d", got)
	}
	for _, bad := range []int{0, 4, 1441} {
		if m.SetOptionsRefreshEvery(bad) == nil {
			t.Fatalf("%d minutes accepted", bad)
		}
	}
	if err := m.SetOptionsRefreshEvery(60); err != nil || m.OptionsRefreshEvery() != time.Hour {
		t.Fatalf("60 minutes: %v %v", err, m.OptionsRefreshEvery())
	}
}
