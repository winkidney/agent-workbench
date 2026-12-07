package workbench

import (
	"regexp"
	"strings"
	"time"
)

// Antigravity's goal and plan handback, which agy acp reports only in what
// the agent writes, never as protocol state:
//
//   - /goal runs inside the turn. agy's prompt tells the model to end the
//     reply with <!-- GOAL_COMPLETE --> once the goal is done, or with
//     <!-- GOAL_CANCELLED --> when the user asked to stop it.
//   - In plan mode, agy hands the plan back for approval by writing an
//     artifact (implementation_plan.md) whose ArtifactMetadata asks for
//     feedback; the reply then only asks in words.
//
// These are agy's own conventions and stay here; Claude and Codex report
// goals and plans natively (goal.go, attention.go).

var agyGoalMarker = regexp.MustCompile(`<!--\s*GOAL_(COMPLETE|CANCELLED)\s*-->`)

// agyGoalCancel is sent for "/goal clear": agy has no such command (it
// would take "clear" as a new goal), but cancels a goal the user asks it to
// stop, with its GOAL_CANCELLED marker.
const agyGoalCancel = "Stop working on the current goal and cancel it."

// agyGoalCommand reads the objective of a "/goal …" message to Antigravity.
func agyGoalCommand(text string) (string, bool) {
	t := strings.TrimSpace(text)
	if !strings.HasPrefix(t, "/goal") {
		return "", false
	}
	rest := t[len("/goal"):]
	if rest != "" && rest[0] != ' ' && rest[0] != '\t' && rest[0] != '\n' {
		return "", false
	}
	return strings.TrimSpace(rest), true
}

// agyGoalOutgoing rewrites "/goal clear" before it is sent: to the cancel
// request while a goal is active, else to nothing (sent is false), ending a
// goal that is already over.
func (m *Manager) agyGoalOutgoing(id, text string) (out string, sent bool) {
	objective, ok := agyGoalCommand(text)
	if !ok || !strings.EqualFold(objective, "clear") {
		return text, true
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	r := m.find(id)
	if r == nil {
		return "", false
	}
	if g := m.agyGoal(r); g != nil && g.Status == "active" {
		return agyGoalCancel, true
	} else if g != nil {
		m.setGoal(r, nil)
	}
	return "", false
}

// agyGoal is the session's goal (m.mu held), restored from the store when
// the workbench restarted during it: agy keeps no goal state to ask for.
func (m *Manager) agyGoal(r *runtime) *Goal {
	if r.goal == nil {
		var g *Goal
		m.store.readSetting("goal:"+r.session.ID, &g)
		r.goal = g
	}
	return r.goal
}

// agyGoalSending records what a message does to the goal as its turn
// starts (m.mu held): "/goal <objective>" sets one, the cancel request
// ends it with the turn.
func (m *Manager) agyGoalSending(r *runtime, text string) {
	if text == agyGoalCancel {
		r.agyGoalCancelling = true
		return
	}
	if objective, ok := agyGoalCommand(text); ok && objective != "" {
		m.setGoal(r, &Goal{Objective: objective, Status: "active", Updated: time.Now().UTC().Format(time.RFC3339)})
	}
}

// agyGoalTurnEnded counts a turn toward the active goal and ends it on
// agy's markers (m.mu held). A cancel request ends it even without the
// marker: the user asked, and agy may hold no goal any more.
func (m *Manager) agyGoalTurnEnded(r *runtime, usage map[string]any) {
	cancelling := r.agyGoalCancelling
	r.agyGoalCancelling = false
	if g := m.agyGoal(r); g == nil || g.Status != "active" {
		return
	}
	marker := ""
	if found := agyGoalMarker.FindAllStringSubmatch(r.reply, -1); len(found) > 0 {
		marker = found[len(found)-1][1]
	}
	// No notice: the request and agy's reply say it, the bar goes, and a
	// notice would sit apart from agy's own records of the turn.
	if marker == "CANCELLED" || cancelling {
		m.setGoal(r, nil)
		return
	}
	g := *r.goal
	g.TokensUsed += num(usage["inputTokens"]) + num(usage["outputTokens"])
	if !r.began.IsZero() {
		g.Seconds += time.Since(r.began).Seconds()
	}
	if marker == "COMPLETE" {
		g.Status = "met"
		g.Updated = time.Now().UTC().Format(time.RFC3339)
	}
	m.setGoal(r, &g)
}

// agyPlanHandback reports whether a tool call is agy handing a plan back
// for approval: an artifact written with a request for feedback.
func agyPlanHandback(update map[string]any) bool {
	meta := obj(obj(update["args"])["ArtifactMetadata"])
	return meta["RequestFeedback"] == true
}

// agyPlanTurnEnded marks a plan waiting for the user's decision when a
// plan-mode turn that handed one back ends normally (m.mu held).
func agyPlanTurnEnded(r *runtime, failed bool) {
	handedBack := r.agyPlanHandedBack
	r.agyPlanHandedBack = false
	if r.effective.Mode == "plan" && handedBack && !failed && !r.interrupted {
		r.planReady = true
	}
}
