package workbench

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Steering sends a message into the turn that is running, as the CLIs do:
// Codex adds it to the active turn (turn/steer). Claude takes a message the
// CLI holds in at its next step, as when Enter is pressed in its TUI while it
// works; SendNow is the TUI's Ctrl+X Ctrl+S for one still waiting.

// SteerResult says what became of a message sent to steer.
type SteerResult struct {
	// Steered: the running turn takes it in.
	Steered bool `json:"steered,omitempty"`
	// Queued: it waits in the workbench queue for the turn to end.
	Queued bool `json:"queued,omitempty"`
	// Sent: no turn was running, so it started one.
	Sent bool `json:"sent,omitempty"`
	// Reason: why it was queued instead of steered.
	Reason string `json:"reason,omitempty"`
}

// steered is a Claude message sent while a turn ran, until a turn answers it.
type steered struct {
	text   string
	images []string
	state  string // the CLI's command_lifecycle state: queued, started
	// The tag of an agent's message (steeredTags).
	routine string
}

// Steer sends text into the running turn, or starts a turn when none runs.
func (m *Manager) Steer(id, text string) (SteerResult, error) { return m.SteerWith(id, text, nil) }

// SteerWith is Steer for a message with images.
func (m *Manager) SteerWith(id, text string, images []string) (SteerResult, error) {
	return m.steerWith(id, text, images, "")
}

// steerWith is SteerWith for a message a tag stands for (an agent's ask or
// tell, agent_messages.go): steered, the tag waits for the end of the turn
// that took it in (steeredTags); queued instead, it goes with the message.
func (m *Manager) steerWith(id, text string, images []string, tag string) (SteerResult, error) {
	if err := checkMessage(text, images); err != nil {
		return SteerResult{}, err
	}
	if m.findUnlocked(id) == nil {
		if err := m.Attach(id); err != nil {
			return SteerResult{}, err
		}
	}
	m.mu.Lock()
	r := m.find(id)
	if r == nil {
		m.mu.Unlock()
		return SteerResult{}, errors.New("session not found")
	}
	running := r.proc != nil && r.ready && r.turn
	agent, cwd := r.session.Agent, r.session.Cwd
	m.mu.Unlock()
	if !running {
		return m.queueInstead(id, text, images, tag, "")
	}
	if isCommand(text) {
		return SteerResult{}, errors.New("commands run after the turn; queue this instead")
	}
	prepared, attach, err := m.prepareFor(agent, cwd, text)
	if err != nil {
		return SteerResult{}, err
	}
	pics, err := m.uploads.Read(images)
	if err != nil {
		return SteerResult{}, err
	}
	if agent == "codex" {
		return m.steerCodex(id, text, prepared, tag, attach, images, pics)
	}
	// Claude's and agy's skills are commands ($name becomes /name).
	if isCommand(prepared) {
		return SteerResult{}, errors.New("skills run after the turn; queue this instead")
	}
	if agent == "agy" {
		return m.steerAgy(id, text, prepared, tag, images, pics)
	}
	return m.steerClaude(id, text, prepared, tag, images, pics)
}

func isCommand(text string) bool {
	t := strings.TrimSpace(text)
	return strings.HasPrefix(t, "/") && !strings.HasPrefix(t, "//")
}

// queueInstead hands the message to the workbench queue, which sends it at
// once when no turn runs.
func (m *Manager) queueInstead(id, text string, images []string, tag, reason string) (SteerResult, error) {
	queued, err := m.enqueue(id, text, images, tag)
	if err != nil {
		return SteerResult{}, err
	}
	if !queued {
		reason = ""
	}
	return SteerResult{Queued: queued, Sent: !queued, Reason: reason}, nil
}

// steeredTag: a tagged message went into the running turn (m.mu held).
func (m *Manager) steeredTag(r *runtime, tag string) {
	if tag == "" {
		return
	}
	r.steeredTags = append(r.steeredTags, tag)
	go m.messageStarted(tag)
}

// unsteeredTag: it did not reach the turn after all (m.mu held).
func unsteeredTag(r *runtime, tag string) {
	if tag != "" {
		r.steeredTags = slices.DeleteFunc(r.steeredTags, func(t string) bool { return t == tag })
	}
}

// steerEnd is how the turn a Codex steer went into ended before turn/steer
// answered: the message is answered with it once Codex confirms it took it.
type steerEnd struct {
	failed        bool
	reason, reply string
}

// dropSteered takes the agents' messages steered into the session's turn,
// Codex steers not confirmed yet included, for the caller to end (m.mu held).
func dropSteered(r *runtime) []string {
	tags := slices.Clone(r.steeredTags)
	for tag := range r.codexSteers {
		if !slices.Contains(tags, tag) {
			tags = append(tags, tag)
		}
	}
	r.steeredTags, r.codexSteers = nil, nil
	return tags
}

// steerable reports whether the session's turn can take a message now, or
// why not ("" when it can).
func (m *Manager) steerable(id string) (r *runtime, reason string) {
	r = m.find(id)
	switch {
	case r == nil || r.proc == nil || !r.turn:
		return r, "the turn had ended"
	case len(r.pending) > 0:
		return r, "answer the pending request first"
	}
	return r, ""
}

func (m *Manager) steerCodex(id, text, prepared, tag string, attach []Skill, images []string, pics []pasted) (SteerResult, error) {
	// turn/steer names the active turn, known once turn/started arrives.
	deadline := time.Now().Add(2 * time.Second)
	var turnID, native string
	for {
		m.mu.Lock()
		r, reason := m.steerable(id)
		if reason != "" {
			m.mu.Unlock()
			return m.queueInstead(id, text, images, tag, reason)
		}
		turnID, native = r.turnID, r.session.NativeID
		if turnID != "" {
			// Shown at once, as a sent message is; Codex's own item replaces it.
			m.emit(r.session.ID, "user", userShown(prepared, pics, map[string]any{"steered": true}))
			if tag != "" {
				// Started once Codex takes it (below).
				r.steeredTags = append(r.steeredTags, tag)
				if r.codexSteers == nil {
					r.codexSteers = map[string]*steerEnd{}
				}
				r.codexSteers[tag] = nil
			}
			m.mu.Unlock()
			break
		}
		m.mu.Unlock()
		if time.Now().After(deadline) {
			return m.queueInstead(id, text, images, tag, "the turn has not started yet")
		}
		time.Sleep(50 * time.Millisecond)
	}
	input := codexInput(attach, prepared, pics)
	_, err := m.rpc(id, "turn/steer", map[string]any{"threadId": native, "input": input, "expectedTurnId": turnID})
	// The turn may have ended, or the session stopped, while Codex had not
	// answered: turnEnded keeps how it ended for the message (codexSteers);
	// a stop ended the message already.
	var end *steerEnd
	inFlight := false
	m.mu.Lock()
	if r := m.find(id); r != nil && tag != "" {
		end, inFlight = r.codexSteers[tag]
		delete(r.codexSteers, tag)
		if err != nil {
			unsteeredTag(r, tag)
		}
	}
	m.mu.Unlock()
	if err != nil {
		m.retract(id, prepared)
		if tag != "" && !inFlight {
			return SteerResult{}, errors.New("its session stopped")
		}
		return m.queueInstead(id, text, images, tag, "Codex did not take it ("+err.Error()+")")
	}
	if inFlight {
		go func() {
			m.messageStarted(tag)
			if end != nil {
				m.messageTurnEnded(tag, id, end.failed, end.reason, end.reply)
			}
		}()
	}
	// A message into the turn answers (or sets aside) Codex's async questions.
	m.mu.Lock()
	if r := m.find(id); r != nil {
		userActed(r)
		m.syncAttention(r)
	}
	m.mu.Unlock()
	return SteerResult{Steered: true}, nil
}

// agySteer is a message steered into an agy turn: as it goes back to the
// queue if agy refuses it, and as the page shows it.
type agySteer struct {
	item  queued
	shown string
}

// agyPromptSettled takes agy's answer to one of the turn's session/prompt
// requests and says whether it ends the turn (m.mu held). An earlier prompt
// a steer took over answers end_turn at once: the turn goes on. A steer agy
// refused (it does while a permission request or question waits) goes back
// to the front of the queue. An answer to no prompt of this turn is late
// and ignored: it must not end the turn again (and send the next queued
// message twice). A running turn that knows no prompt ends as before.
func (m *Manager) agyPromptSettled(r *runtime, id string, v map[string]any) bool {
	at := slices.Index(r.agyPrompts, id)
	if at < 0 {
		return len(r.agyPrompts) == 0 && r.turn
	}
	r.agyPrompts = slices.Delete(r.agyPrompts, at, at+1)
	steer, isSteer := r.agySteers[id]
	delete(r.agySteers, id)
	if isSteer && v["error"] != nil {
		unsteeredTag(r, steer.item.Routine)
		m.emit(r.session.ID, "retract", map[string]any{"text": steer.shown})
		r.queue = append([]queued{steer.item}, r.queue...)
		m.emitQueue(r)
		m.emit(r.session.ID, "error", map[string]any{"message": "Antigravity did not take the message sent during its turn (" + rpcErrorText(v["error"]) + "); it waits in the queue."})
		// The turn it was sent into still runs.
		if len(r.agyPrompts) > 0 {
			return false
		}
		return true
	}
	if at < len(r.agyPrompts) {
		// Taken over by a later prompt: what it used so far still counts.
		if v["error"] == nil {
			m.recordAgyTurnUsageLocked(r, obj(obj(v["result"])["usage"]))
		}
		return false
	}
	return true
}

// rpcErrorText is a JSON-RPC error as one line.
func rpcErrorText(e any) string {
	if msg := str(obj(e)["message"]); msg != "" {
		return msg
	}
	return fmt.Sprint(e)
}

// steerAgy sends the message as another session/prompt while one runs: agy
// takes it in at its next step (a running tool finishes first), answers the
// earlier prompt at once with end_turn, and ends the turn with this one's
// answer (agyPromptSettled).
func (m *Manager) steerAgy(id, text, prepared, tag string, images []string, pics []pasted) (SteerResult, error) {
	m.mu.Lock()
	r, reason := m.steerable(id)
	if reason == "" && len(r.agyPrompts) == 0 {
		reason = "the turn has not started yet"
	}
	if reason != "" {
		m.mu.Unlock()
		return m.queueInstead(id, text, images, tag, reason)
	}
	prompt := "turn:" + token()
	r.agyPrompts = append(r.agyPrompts, prompt)
	if r.agySteers == nil {
		r.agySteers = map[string]agySteer{}
	}
	r.agySteers[prompt] = agySteer{item: queued{ID: token()[:12], Text: text, Images: images, Routine: tag}, shown: prepared}
	m.steeredTag(r, tag)
	m.emit(r.session.ID, "user", userShown(prepared, pics, map[string]any{"steered": true}))
	err := r.proc.Input(map[string]any{
		"jsonrpc": "2.0",
		"id":      prompt,
		"method":  "session/prompt",
		"params": map[string]any{
			"sessionId": r.session.NativeID,
			"prompt":    agyPromptBlocks(prepared, pics),
		},
	})
	if err != nil {
		r.agyPrompts = r.agyPrompts[:len(r.agyPrompts)-1]
		delete(r.agySteers, prompt)
		unsteeredTag(r, tag)
		m.mu.Unlock()
		m.retract(id, prepared)
		return m.queueInstead(id, text, images, tag, "Antigravity did not take it ("+err.Error()+")")
	}
	userActed(r)
	m.syncAttention(r)
	m.mu.Unlock()
	return SteerResult{Steered: true}, nil
}

func (m *Manager) steerClaude(id, text, prepared, tag string, images []string, pics []pasted) (SteerResult, error) {
	m.mu.Lock()
	r, reason := m.steerable(id)
	if reason != "" {
		m.mu.Unlock()
		return m.queueInstead(id, text, images, tag, reason)
	}
	u := uuid.NewString()
	if r.steering == nil {
		r.steering = map[string]*steered{}
	}
	r.steering[u] = &steered{text: prepared, images: images, routine: tag}
	m.steeredTag(r, tag)
	// Claude does not echo the message on its stream; history shows it later.
	// The uuid lets the page offer send-now while it waits.
	m.emit(r.session.ID, "user", userShown(prepared, pics, map[string]any{"steered": true, "uuid": u, "sendNow": r.caps["interrupt_send_now_v1"]}))
	err := r.proc.Input(map[string]any{"type": "user", "uuid": u, "message": map[string]any{"role": "user", "content": claudeContent(prepared, pics)}, "parent_tool_use_id": nil, "session_id": r.session.NativeID})
	if err != nil {
		delete(r.steering, u)
		unsteeredTag(r, tag)
	}
	m.mu.Unlock()
	if err != nil {
		m.retract(id, prepared)
		return SteerResult{}, err
	}
	return SteerResult{Steered: true}, nil
}

// SendNow asks Claude to take a steered message that is still waiting in
// now, as its TUI's send-now key (Ctrl+X Ctrl+S) does. It is not a stop: the
// CLI moves what the turn waits on to the background, or ends the turn (a
// reply in progress is cut off) and runs the message next. It reports the
// CLI's answer (moved, aborted, nothing_waiting, …).
func (m *Manager) SendNow(id, u string) (string, error) {
	m.mu.Lock()
	r := m.find(id)
	if r == nil || r.proc == nil {
		m.mu.Unlock()
		return "", errors.New("session is not running")
	}
	s, waiting := r.steering[u]
	supported := r.caps["interrupt_send_now_v1"]
	m.mu.Unlock()
	switch {
	case !supported:
		return "", errors.New("this Claude Code version has no send-now")
	case !waiting || s.state == "started":
		return "", errors.New("Claude has already taken this message in")
	}
	res, err := m.rpc(id, "interrupt", map[string]any{"send_now": true, "message_uuid": u})
	if err != nil {
		return "", err
	}
	return str(res["send_now"]), nil
}

// retract takes back a message shown as steered that did not reach the turn.
func (m *Manager) retract(id, text string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r := m.find(id); r != nil {
		m.emit(r.session.ID, "retract", map[string]any{"text": text})
	}
}

// claudeLifecycle follows a steered message through Claude's
// command_lifecycle frames. A cancelled one goes back to the workbench queue,
// paused, so it is not lost. Runs with m.mu held.
func (m *Manager) claudeLifecycle(r *runtime, v map[string]any) {
	u := str(v["command_uuid"])
	s, ok := r.steering[u]
	if !ok {
		return
	}
	state := str(v["state"])
	switch state {
	case "completed":
		delete(r.steering, u)
	case "cancelled":
		delete(r.steering, u)
		unsteeredTag(r, s.routine)
		r.queue = append([]queued{{ID: token()[:12], Text: s.text, Images: s.images, Routine: s.routine}}, r.queue...)
		r.queuePaused = true
		m.emitQueue(r)
	default:
		s.state = state
	}
	// The page shows a steer as waiting until a turn takes it in.
	m.emit(r.session.ID, "steer", map[string]any{"uuid": u, "state": state})
}

// SteerQueued takes a message out of the workbench queue and steers it; it
// goes back to the front of the queue if that fails.
func (m *Manager) SteerQueued(id, qid string) (SteerResult, error) {
	m.mu.Lock()
	r := m.find(id)
	if r == nil {
		m.mu.Unlock()
		return SteerResult{}, errors.New("session not found")
	}
	var item queued
	found := false
	for i, q := range r.queue {
		if q.ID == qid {
			item, found = q, true
			r.queue = append(r.queue[:i:i], r.queue[i+1:]...)
			break
		}
	}
	if !found {
		m.mu.Unlock()
		return SteerResult{}, errors.New("queued message not found")
	}
	if len(r.queue) == 0 {
		r.queuePaused = false
	}
	m.emitQueue(r)
	m.mu.Unlock()
	res, err := m.SteerWith(id, item.Text, item.Images)
	if err == nil && item.Routine != "" {
		// Put into the running turn: that turn answers it, unless it
		// answers something else already.
		m.mu.Lock()
		if r := m.find(id); r != nil && r.routineRun == "" {
			r.routineRun = item.Routine
		} else {
			go m.endTagged(item.Routine, id, "the user put it into a turn that was answering something else")
		}
		m.mu.Unlock()
	}
	if err != nil {
		m.mu.Lock()
		if r := m.find(id); r != nil {
			r.queue = append([]queued{item}, r.queue...)
			m.emitQueue(r)
		}
		m.mu.Unlock()
	}
	return res, err
}

// claudeSteerWaiting: the tagged message is a Claude steer the CLI holds
// and has not taken into a turn yet (m.mu held).
func claudeSteerWaiting(r *runtime, tag string) bool {
	for _, s := range r.steering {
		if s.routine == tag && s.state != "started" {
			return true
		}
	}
	return false
}
