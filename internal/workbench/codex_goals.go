package workbench

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"sync"
	"time"
)

// Codex leaves goal changes out of a thread's history: setting or editing a
// goal is recorded only in the rollout, as a thread_goal_updated event (its
// user message is internal context, which thread/turns/list hides). The
// page's "Goal set" and "Goal updated" notices were live only, so a reload
// lost them. The rollout's goal events are read here, incrementally like
// usage, and put into history pages by time.

// goalChange is one change of a thread's goal, as a history notice.
type goalChange struct {
	At   string `json:"at"` // the record's timestamp (RFC 3339)
	Text string `json:"text"`
}

// goalState is the goal as the last event left it: Codex writes an event for
// every progress update too (tokens, time), which is not a change.
type goalState struct {
	Created   float64 `json:"created"`
	Objective string  `json:"objective"`
	Status    string  `json:"status"`
}

// goalScan is how far a record was read, kept in the store's cache so a
// large rollout is read once, then only what was appended.
type goalScan struct {
	Path    string       `json:"path"`
	Stamp   string       `json:"stamp,omitempty"` // a compressed record: read whole, once
	Offset  int64        `json:"offset"`
	Last    *goalState   `json:"last,omitempty"`
	Changes []goalChange `json:"changes,omitempty"`
}

var goalScans sync.Mutex

var goalMarker = []byte(`"thread_goal_updated"`)

// goalLine is whether a record line can be a goal event: its type is near
// its start, before the payload's goal.
func goalLine(line []byte) bool {
	head := line
	if len(head) > 512 {
		head = head[:512]
	}
	return bytes.Contains(head, goalMarker)
}

// add takes one record line.
func (g *goalScan) add(line []byte) {
	var v struct {
		Timestamp string `json:"timestamp"`
		Type      string `json:"type"`
		Payload   struct {
			Type string `json:"type"`
			Goal *struct {
				Objective string  `json:"objective"`
				Status    string  `json:"status"`
				CreatedAt float64 `json:"createdAt"`
			} `json:"goal"`
		} `json:"payload"`
	}
	if json.Unmarshal(line, &v) != nil || v.Type != "event_msg" || v.Payload.Type != "thread_goal_updated" || v.Payload.Goal == nil {
		return
	}
	next := goalState{Created: v.Payload.Goal.CreatedAt, Objective: v.Payload.Goal.Objective, Status: v.Payload.Goal.Status}
	if text := goalChangeText(g.Last, next); text != "" {
		g.Changes = append(g.Changes, goalChange{At: v.Timestamp, Text: text})
	}
	g.Last = &next
}

// goalChangeText words a change as the page's live notices do (commands.go
// codexGoal, goal.go goalNotice), or "" when only progress changed.
func goalChangeText(prev *goalState, next goalState) string {
	switch {
	case prev == nil || prev.Created != next.Created:
		return "Goal set: " + next.Objective
	case prev.Objective != next.Objective:
		return "Goal updated: " + next.Objective
	case prev.Status == next.Status:
		return ""
	}
	switch next.Status {
	case "active":
		return "Goal resumed."
	case "paused":
		return "Goal paused"
	case "complete":
		return "Goal achieved"
	case "blocked":
		return "Goal stalled"
	case "usageLimited":
		return "Goal hit usage limits"
	case "budgetLimited":
		return "Goal reached its token budget"
	}
	return "Goal " + next.Status
}

// codexGoalChanges reads a Codex session's goal changes from its rollout:
// the part appended since the last read, or a compressed record once.
func (m *Manager) codexGoalChanges(id string) []goalChange {
	file, ok := m.catalog.record(id)
	if !ok {
		return nil
	}
	info, err := os.Stat(file.Path)
	if err != nil {
		return nil
	}
	goalScans.Lock()
	defer goalScans.Unlock()
	key := "codex_goals:" + id
	var g goalScan
	m.store.cacheGet(key, &g)
	stamp := ""
	if file.Zstd {
		stamp = fmt.Sprintf("%d:%d", info.Size(), info.ModTime().UnixNano())
	}
	if g.Path != file.Path || (file.Zstd && g.Stamp != stamp) || (!file.Zstd && info.Size() < g.Offset) {
		// Another file (compressed, restored, moved), a changed compressed
		// one or a rewritten one: read it from the start.
		g = goalScan{Path: file.Path}
	}
	if (file.Zstd && g.Stamp == stamp) || (!file.Zstd && info.Size() == g.Offset) {
		return g.Changes
	}
	var r io.ReadCloser
	if file.Zstd {
		r, err = file.open()
	} else {
		var f *os.File
		if f, err = os.Open(file.Path); err == nil {
			if _, err = f.Seek(g.Offset, io.SeekStart); err != nil {
				f.Close()
			}
			r = f
		}
	}
	if err != nil {
		return g.Changes
	}
	defer r.Close()
	read, err := eachRecordLine(r, file.Zstd, goalLine, g.add)
	if err != nil {
		return g.Changes
	}
	if file.Zstd {
		g.Stamp = stamp
	} else {
		g.Offset += read
	}
	if err := m.store.cacheSet(key, g); err != nil {
		fmt.Fprintln(os.Stderr, "cache goal changes:", err)
	}
	return g.Changes
}

// withGoalChanges puts a Codex session's goal changes into a history page by
// time: each before the first item that started after it. A page holds the
// changes from its first item on (all of them for the oldest page); one that
// a newer page also holds has the same key there, and the page keeps one.
func withGoalChanges(events []Event, changes []goalChange, oldest bool, session string) []Event {
	if len(changes) == 0 {
		return events
	}
	started := func(e Event) (int64, bool) {
		var v struct {
			Params struct {
				Item struct {
					StartedAtMs *int64 `json:"startedAtMs"`
				} `json:"item"`
			} `json:"params"`
		}
		if json.Unmarshal(e.Data, &v) != nil || v.Params.Item.StartedAtMs == nil {
			return 0, false
		}
		return *v.Params.Item.StartedAtMs, true
	}
	var from int64
	if !oldest {
		found := false
		for _, e := range events {
			if from, found = started(e); found {
				break
			}
		}
		if !found {
			return events
		}
	}
	type timed struct {
		at int64
		c  goalChange
	}
	pending := []timed{}
	for _, c := range changes {
		t, err := time.Parse(time.RFC3339Nano, c.At)
		if err != nil {
			continue
		}
		if at := t.UnixMilli(); oldest || at >= from {
			pending = append(pending, timed{at, c})
		}
	}
	sort.SliceStable(pending, func(i, j int) bool { return pending[i].at < pending[j].at })
	notice := func(c goalChange) Event {
		b, _ := json.Marshal(map[string]any{"text": c.Text, "id": "goal:" + c.At})
		return Event{Session: session, Kind: "notice", Data: b, Time: c.At}
	}
	out := make([]Event, 0, len(events)+len(pending))
	for _, e := range events {
		if at, ok := started(e); ok {
			for len(pending) > 0 && pending[0].at < at {
				out = append(out, notice(pending[0].c))
				pending = pending[1:]
			}
		}
		out = append(out, e)
	}
	for _, p := range pending {
		out = append(out, notice(p.c))
	}
	return out
}
