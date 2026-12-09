package workbench

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Agents asking and telling each other (docs/architecture.md#agent-messages). A message has an id and
// its sender's session; the receiver's answer at the end of the turn that
// handled an ask goes back to that session (or `reply` sends one). The
// queue tags a message with "msg:<id>" (an ask or tell) or "rep:<id>" (a
// reply), as it tags a routine's run, so the turn that handles it is known.

const (
	// The caller a background run of an assistant names (no session).
	backgroundCaller = "background:"
	msgTag           = "msg:"
	repTag           = "rep:"
	// An ask sent while handling an ask is one level deeper; deeper than
	// this is refused (agents passing a question on and on).
	messageDepthMax = 4
	// An ask sent while handling an answer is one more round at the same
	// level: an agent working through steps with another. More rounds than
	// this in a row are refused (two agents asking back for ever).
	messageRoundsMax = 20
	// Messages that came, one from another, of one message sent outside
	// them (in a turn of the user's, say). Both kinds of ask can follow any
	// message, so the limits above alone would let tens of thousands come
	// of it.
	messageTreeMax = 60
	// Messages a session may send in messageRateWindow.
	messageRateMax    = 30
	messageRateWindow = 10 * time.Minute
)

// AgentMessage is one message an agent sent another, and its answer.
type AgentMessage struct {
	ID string `json:"id"`
	// ask (an answer goes back) or tell.
	Kind      string `json:"kind"`
	From      string `json:"from,omitempty"`
	FromLabel string `json:"fromLabel"`
	// The sender's assistant, if any: where an answer goes when the
	// sender's session is gone.
	FromDir string `json:"fromDir,omitempty"`
	// What it was sent to (an assistant's folder or a session id), and the
	// session that got it.
	To        string `json:"to"`
	ToLabel   string `json:"toLabel"`
	ToSession string `json:"toSession,omitempty"`
	Text      string `json:"text"`
	// queued | working | answered | failed | told | undeliverable
	Status string `json:"status"`
	// The answer, and how it went back: "" | queued | delivered |
	// undeliverable.
	Reply       string `json:"reply,omitempty"`
	ReplyStatus string `json:"replyStatus,omitempty"`
	// Where the answer went (the sender's session, or its assistant's
	// current topic).
	ReplyTo string `json:"replyTo,omitempty"`
	Depth   int    `json:"depth"`
	// Asks in a row, each sent while handling an answer to the one before.
	Rounds int `json:"rounds,omitempty"`
	// The message this one came of, sent outside any message's turn (its
	// own id when it was).
	Root     string `json:"root,omitempty"`
	Created  string `json:"created"`
	Answered string `json:"answered,omitempty"`
	// Waiting in a queue the user paused (computed, not stored).
	Held bool `json:"held,omitempty"`
	// Sent with --now: steered into the receiver's running turn, if one ran.
	Now bool `json:"now,omitempty"`
}

func (s *Store) saveMessage(v AgentMessage) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT INTO agent_messages(id,created,sender,data) VALUES(?,?,?,?) ON CONFLICT(id) DO UPDATE SET data=excluded.data`, v.ID, v.Created, v.From, string(b))
	return err
}

func (s *Store) message(id string) (AgentMessage, error) {
	var data string
	if err := s.db.QueryRow(`SELECT data FROM agent_messages WHERE id=?`, id).Scan(&data); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return AgentMessage{}, fmt.Errorf("no message %s", id)
		}
		return AgentMessage{}, err
	}
	var v AgentMessage
	return v, json.Unmarshal([]byte(data), &v)
}

// messagesOf counts the messages that came of root, root among them.
func (s *Store) messagesOf(root string) int {
	var n int
	s.db.QueryRow(`SELECT count(*) FROM agent_messages WHERE id=? OR json_extract(data,'$.root')=?`, root, root).Scan(&n)
	return n
}

func (s *Store) messagesWhere(where string, args ...any) ([]AgentMessage, error) {
	rows, err := s.db.Query(`SELECT data FROM agent_messages WHERE `+where+` ORDER BY created`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AgentMessage
	for rows.Next() {
		var data string
		if rows.Scan(&data) != nil {
			continue
		}
		var v AgentMessage
		if json.Unmarshal([]byte(data), &v) == nil {
			out = append(out, v)
		}
	}
	return out, rows.Err()
}

// pruneMessages keeps a month of messages.
func (s *Store) pruneMessages(now time.Time) {
	s.db.Exec(`DELETE FROM agent_messages WHERE created < ?`, now.Add(-30*24*time.Hour).UTC().Format(time.RFC3339Nano))
}

func (m *Manager) updateMessage(id string, change func(*AgentMessage)) (AgentMessage, error) {
	m.msgMu.Lock()
	defer m.msgMu.Unlock()
	v, err := m.store.message(id)
	if err != nil {
		return v, err
	}
	change(&v)
	return v, m.store.saveMessage(v)
}

// AgentMessageRequest is an ask or a tell from an agent.
type AgentMessageRequest struct {
	Caller string `json:"caller"`
	To     string `json:"to"`
	Text   string `json:"text"`
	Ask    bool   `json:"ask"`
	// Now: into the receiver's running turn (a steer) rather than after it.
	Now bool `json:"now,omitempty"`
}

// AgentMessageResult says where a message went and how far it got.
type AgentMessageResult struct {
	Message AgentMessage `json:"message"`
	// sent | steered (into the running turn) | queued | held (in a queue
	// the user paused)
	State string `json:"state"`
	Ahead int    `json:"ahead,omitempty"`
}

// AgentAsk sends an ask (an answer comes back) or a tell to an assistant or
// a session.
func (m *Manager) AgentAsk(req AgentMessageRequest) (AgentMessageResult, error) {
	text := strings.TrimSpace(req.Text)
	if text == "" {
		return AgentMessageResult{}, errors.New("the message is empty")
	}
	if len(text) > agentMessageMax {
		return AgentMessageResult{}, fmt.Errorf("the message: at most %d bytes", agentMessageMax)
	}
	from, fromOK := m.callerSession(req.Caller)
	v := AgentMessage{ID: "m-" + token()[:8], Kind: "tell", Text: text, Created: time.Now().UTC().Format(time.RFC3339Nano), Now: req.Now}
	if req.Ask {
		v.Kind = "ask"
	}
	v.FromLabel = "a terminal"
	if dir, ok := strings.CutPrefix(req.Caller, backgroundCaller); ok {
		// A background run: no session to answer to; ask --wait takes the
		// answer.
		for _, a := range m.Assistants() {
			if a.Dir == dir {
				v.FromDir, v.FromLabel = a.Dir, a.Name+" (a background run)"
			}
		}
	}
	if fromOK {
		v.From = from.ID
		v.FromLabel = from.Title
		if a, ok := m.assistantAt(from.Cwd); ok {
			v.FromDir, v.FromLabel = a.Dir, a.Name+": "+from.Title
		}
		// Handling a message, an ask is one level deeper (and starts its
		// own rounds); handling the answer to one, it is one more round at
		// that message's level. A turn of the user's starts again.
		v.Root = v.ID
		// Handling several (messages sent --now into the turn), it counts
		// from the deepest.
		for _, h := range m.handlingMessages(from.ID) {
			p, err := m.store.message(h.id)
			if err != nil {
				continue
			}
			depth, rounds := p.Depth+1, 0
			if h.answer {
				depth, rounds = p.Depth, p.Rounds+1
			}
			if v.Root != v.ID && (depth < v.Depth || depth == v.Depth && rounds <= v.Rounds) {
				continue
			}
			v.Depth, v.Rounds, v.Root = depth, rounds, p.Root
			if v.Root == "" {
				v.Root = p.ID
			}
		}
		if v.Depth > messageDepthMax {
			return AgentMessageResult{}, fmt.Errorf("refused: %d agents in a row asked each other; answer with what you have (the user can tell you to go on)", v.Depth)
		}
		if v.Rounds > messageRoundsMax {
			return AgentMessageResult{}, fmt.Errorf("refused: %d asks in a row, each after an answer, without the user; report what you have to the user, who can tell you to go on", v.Rounds)
		}
		if v.Root != v.ID {
			if n := m.store.messagesOf(v.Root); n >= messageTreeMax {
				return AgentMessageResult{}, fmt.Errorf("refused: %d messages between agents already came of one message, without the user; report what you have to the user, who can tell you to go on", n)
			}
		}
		since := time.Now().Add(-messageRateWindow).UTC().Format(time.RFC3339Nano)
		if recent, _ := m.store.messagesWhere(`sender=? AND created>?`, from.ID, since); len(recent) >= messageRateMax {
			return AgentMessageResult{}, fmt.Errorf("refused: at most %d messages in %s from one session", messageRateMax, messageRateWindow)
		}
	}
	target, err := m.messageTarget(req.To)
	if err != nil {
		return AgentMessageResult{}, err
	}
	if fromOK && (target.session == from.ID || (target.dir != "" && target.dir == v.FromDir && m.continuousDir(target.dir))) {
		return AgentMessageResult{}, errors.New("that is this session (or its assistant's conversation)")
	}
	v.To, v.ToLabel, v.Status = req.To, target.label, "queued"
	if err := m.store.saveMessage(v); err != nil {
		return AgentMessageResult{}, err
	}
	return m.deliverMessage(v, target)
}

type messageTarget struct {
	dir     string // an assistant's folder: its topic, or a new session
	session string // a session id
	label   string
}

// messageTarget resolves "main", "moss", an assistant's folder, a session id
// or a unique prefix of one (six characters at least). A continuous
// assistant's earlier topic stands for the assistant (its current topic).
func (m *Manager) messageTarget(to string) (messageTarget, error) {
	to = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(to, "%"), "%"))
	if to == "" {
		return messageTarget{}, errors.New("to whom? an assistant's folder or a session id (agent-workbench sessions lists them)")
	}
	assistants := m.Assistants()
	for _, a := range assistants {
		if a.Dir == to || (a.Dir == "main" && strings.EqualFold(to, mainName)) || strings.EqualFold(a.Name, to) {
			if !a.Enabled {
				return messageTarget{}, fmt.Errorf("%s is turned off", a.Name)
			}
			return messageTarget{dir: a.Dir, label: a.Name}, nil
		}
	}
	if len(to) < 6 {
		return messageTarget{}, fmt.Errorf("no assistant %q (and a session id needs six characters at least)", to)
	}
	list, err := m.NativeList()
	if err != nil {
		return messageTarget{}, err
	}
	var found []Session
	for _, s := range list {
		if s.ID == to {
			found = []Session{s}
			break
		}
		// The id, or its own part after the agent's ("claude:…"), as the
		// page's "%" names it.
		own := s.ID[strings.Index(s.ID, ":")+1:]
		if strings.HasPrefix(s.ID, to) || strings.HasPrefix(own, to) {
			found = append(found, s)
		}
	}
	switch {
	case len(found) == 0:
		return messageTarget{}, fmt.Errorf("no assistant or session %q (agent-workbench sessions lists them)", to)
	case len(found) > 1:
		return messageTarget{}, fmt.Errorf("%q is the start of %d sessions' ids: give more of it", to, len(found))
	}
	s := found[0]
	if s.ParentID != "" {
		return messageTarget{}, fmt.Errorf("%q is part of another session: send to that one", s.Title)
	}
	if s.Archived {
		return messageTarget{}, fmt.Errorf("%q is archived: ask the user, or send to its assistant", s.Title)
	}
	for _, a := range assistants {
		if a.Path == s.Cwd && a.Sessions == "continuous" && a.Current != "" && a.Current != s.ID {
			// An earlier topic: the assistant carries on in its current one.
			return messageTarget{dir: a.Dir, label: a.Name}, nil
		}
	}
	label := s.Title
	if a, ok := m.assistantAt(s.Cwd); ok {
		label = a.Name + ": " + s.Title
	}
	return messageTarget{session: s.ID, label: label}, nil
}

func (m *Manager) assistantAt(cwd string) (Assistant, bool) {
	if cwd == "" {
		return Assistant{}, false
	}
	for _, a := range m.Assistants() {
		if a.Path == cwd || resolved(a.Path) == resolved(cwd) {
			return a, true
		}
	}
	return Assistant{}, false
}

// messageHeader starts what the receiver gets: who sent it, its id, and
// how to answer.
func messageHeader(v AgentMessage) string {
	label := strings.ReplaceAll(strings.ReplaceAll(v.FromLabel, "]", ")"), "\n", " ")
	head := agentMessagePrefix + label + " · message " + v.ID
	note := "(Workbench: no answer is expected. To answer anyway: \"$AGENT_WORKBENCH_BIN\" reply " + v.ID + " \"…\")"
	if v.Kind == "ask" {
		head += " · reply expected"
		note = "(Workbench: your last reply in this turn goes back to the sender as your answer, so write it for them. To answer separately or later: \"$AGENT_WORKBENCH_BIN\" reply " + v.ID + " \"…\")"
		if v.Now {
			note = "(Workbench: the sender needs this now, so it may reach you in the middle of other work. Answer it first with \"$AGENT_WORKBENCH_BIN\" reply " + v.ID + " \"…\", then carry on with what you were doing; if you do not, your last reply in this turn goes back to the sender as your answer.)"
		}
	} else if v.Now {
		note = "(Workbench: sent now, so it may reach you in the middle of other work: take it into account and carry on. No answer is expected. To answer anyway: \"$AGENT_WORKBENCH_BIN\" reply " + v.ID + " \"…\")"
	}
	if v.Now {
		head += " · now"
	}
	return head + "]\n\n" + v.Text + "\n\n" + note
}

func (m *Manager) deliverMessage(v AgentMessage, t messageTarget) (AgentMessageResult, error) {
	text := messageHeader(v)
	var sid string
	var queued, steered bool
	var err error
	if v.Now && t.dir != "" {
		// An assistant's ongoing conversation takes it as a session would.
		if cur := m.assistantTopicNow(t.dir); cur != "" {
			t = messageTarget{session: cur, label: t.label}
		}
	}
	if v.Now && t.session != "" {
		sid = t.session
		var res SteerResult
		res, err = m.steerWith(sid, text, nil, msgTag+v.ID)
		queued, steered = res.Queued, res.Steered
	} else if t.dir != "" {
		var s Session
		s, queued, err = m.AssistantMessage(t.dir, text, nil, msgTag+v.ID)
		sid = s.ID
	} else {
		sid = t.session
		queued, err = m.enqueue(sid, text, nil, msgTag+v.ID)
	}
	if err != nil && sid == "" {
		m.updateMessage(v.ID, func(x *AgentMessage) { x.Status = "undeliverable" })
		return AgentMessageResult{}, err
	}
	// A session was made and given it, though not confirmed in time: it is
	// on its way (an error here would have the sender send it again).
	v, _ = m.updateMessage(v.ID, func(x *AgentMessage) { x.ToSession = sid })
	res := AgentMessageResult{Message: v, State: "sent"}
	if steered {
		res.State = "steered"
	}
	if queued {
		res.State = "queued"
		m.mu.Lock()
		if r := m.find(sid); r != nil {
			res.Ahead = len(r.queue) - 1
			if r.queuePaused {
				res.State = "held"
			}
		}
		m.mu.Unlock()
	}
	return res, nil
}

type handled struct {
	id     string
	answer bool
}

// handlingMessages are the messages the session's current turn handles:
// the one it was started for, if any, and those sent --now into it; answer
// says the turn handles the answer to it (the session asked it) rather than
// the message itself.
func (m *Manager) handlingMessages(session string) []handled {
	m.mu.Lock()
	defer m.mu.Unlock()
	r := m.find(session)
	if r == nil {
		return nil
	}
	var out []handled
	for _, tag := range append([]string{r.routineRun}, r.steeredTags...) {
		if id, ok := strings.CutPrefix(tag, msgTag); ok {
			out = append(out, handled{id, false})
		} else if id, ok := strings.CutPrefix(tag, repTag); ok {
			out = append(out, handled{id, true})
		}
	}
	return out
}

func (m *Manager) continuousDir(dir string) bool {
	for _, a := range m.Assistants() {
		if a.Dir == dir {
			return a.Sessions == "continuous"
		}
	}
	return false
}

// endTagged ends what a queue's tag stands for when its message never gets
// a turn (removed, stopped, its session deleted): a routine run fails, an
// ask's sender is told, an answer is marked as not delivered.
func (m *Manager) endTagged(tag, session, reason string) {
	switch {
	case strings.HasPrefix(tag, msgTag):
		id := strings.TrimPrefix(tag, msgTag)
		if v, err := m.store.message(id); err == nil && v.Kind == "tell" {
			m.updateMessage(id, func(x *AgentMessage) { x.Status = "undeliverable" })
			return
		}
		m.messageTurnEnded(tag, session, true, reason, "")
	case strings.HasPrefix(tag, repTag):
		m.updateMessage(strings.TrimPrefix(tag, repTag), func(x *AgentMessage) { x.ReplyStatus = "undeliverable" })
	default:
		m.routineTurnEnded(tag, session, true, reason, "")
	}
}

// messageStarted: a turn began with a tagged message (manager.go send).
func (m *Manager) messageStarted(tag string) {
	switch {
	case strings.HasPrefix(tag, msgTag):
		m.updateMessage(strings.TrimPrefix(tag, msgTag), func(v *AgentMessage) {
			if v.Status == "queued" {
				v.Status = "working"
				if v.Kind == "tell" {
					v.Status = "told"
				}
			}
		})
	case strings.HasPrefix(tag, repTag):
		m.updateMessage(strings.TrimPrefix(tag, repTag), func(v *AgentMessage) {
			if v.ReplyStatus == "queued" || v.ReplyStatus == "sending" {
				v.ReplyStatus = "delivered"
			}
		})
	}
}

// messageTurnEnded: the turn that handled a message ended. An ask nobody
// answered with `reply` gets the turn's last reply sent back; a turn that
// failed sends back why.
func (m *Manager) messageTurnEnded(tag, session string, failed bool, reason, reply string) {
	if !strings.HasPrefix(tag, msgTag) {
		return
	}
	id := strings.TrimPrefix(tag, msgTag)
	v, err := m.store.message(id)
	if err != nil || v.Kind != "ask" || v.Status == "answered" || v.Status == "failed" {
		return
	}
	answer := strings.TrimSpace(reply)
	status := "answered"
	if failed || answer == "" {
		status = "failed"
		if reason == "" {
			reason = "it ended its turn without an answer"
		}
		answer = fmt.Sprintf("(Workbench: no answer: %s. Its session is %s; ask again, or tell the user.)", reason, shortID(session))
	}
	m.sendAnswer(id, session, answer, status)
}

// AgentReply answers a message: sent back to its sender's session.
func (m *Manager) AgentReply(caller, id, text string) (AgentMessage, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return AgentMessage{}, errors.New("the reply is empty")
	}
	if len(text) > agentMessageMax {
		return AgentMessage{}, fmt.Errorf("the reply: at most %d bytes", agentMessageMax)
	}
	v, err := m.store.message(strings.TrimSpace(id))
	if err != nil {
		return v, err
	}
	session := v.ToSession
	if s, ok := m.callerSession(caller); ok {
		if s.ID == v.From && v.From != "" {
			return v, errors.New("this session sent that message: reply answers messages sent to you")
		}
		session = s.ID
	}
	return m.sendAnswer(v.ID, session, text, "answered")
}

// sendAnswer sends an answer back to where the message came from: the
// sender's session; when that is gone or an earlier topic of a continuous
// assistant, that assistant's current topic.
func (m *Manager) sendAnswer(id, from, answer, status string) (AgentMessage, error) {
	v, err := m.store.message(id)
	if err != nil {
		return v, err
	}
	// An answer to a question sent back to this session (docs/architecture.md#standing-approvals): it
	// answers the waiting question, not a new turn of the asker's.
	if f, ok := m.forwarded.take(id); ok {
		replyStatus := "delivered"
		switch {
		case f.done:
			// Answered on the screen meanwhile: kept, nothing to do.
		case status != "answered":
			// The asking session could not answer (its turn failed, the
			// workbench restarted): the question waits for the user.
			m.emit(f.r.session.ID, "notice", map[string]any{"text": "The session that asked could not answer; the question waits for you.", "tone": "warn"})
			replyStatus = "undeliverable"
		default:
			if err := m.answerForwarded(f, answer); err != nil {
				replyStatus = "undeliverable"
			}
		}
		return m.updateMessage(id, func(x *AgentMessage) {
			x.Status, x.Reply, x.ReplyStatus, x.ReplyTo = status, answer, replyStatus, x.From
			x.Answered = time.Now().UTC().Format(time.RFC3339Nano)
			if x.ToSession == "" {
				x.ToSession = from
			}
		})
	}
	// Who answers, as it was asked (an assistant's name, or a session's
	// title then); the session's own title may be the message itself.
	label := strings.ReplaceAll(strings.ReplaceAll(v.ToLabel, "]", ")"), "\n", " ")
	text := "[Reply from " + label + " · session " + shortID(from) + " · to your message " + v.ID + "]\n\n" + answer
	// Kept before it is sent: the sender's turn may start (and say it was
	// delivered) before this returns.
	if _, err := m.updateMessage(id, func(x *AgentMessage) {
		if x.Status == "answered" && x.Reply != "" {
			// A later answer adds to the first.
			answer = x.Reply + "\n\n" + answer
		}
		x.Status, x.Reply, x.ReplyStatus = status, answer, "sending"
		x.Answered = time.Now().UTC().Format(time.RFC3339Nano)
		if x.ToSession == "" {
			x.ToSession = from
		}
	}); err != nil {
		return v, err
	}
	replyTo, replyStatus := "", "undeliverable"
	if v.From != "" {
		dest, dir := m.answerDestination(v)
		var deliverErr error
		switch {
		case dest != "":
			_, deliverErr = m.enqueue(dest, text, nil, repTag+v.ID)
			replyTo = dest
		case dir != "":
			// Another topic than the one that asked: with the question.
			q := []rune(v.Text)
			if len(q) > 300 {
				q = append(q[:300], '…')
			}
			var s Session
			s, _, deliverErr = m.AssistantMessage(dir, text+"\n\n(Workbench: it answers what "+shortID(v.From)+" asked: \""+string(q)+"\")", nil, repTag+v.ID)
			replyTo = s.ID
		default:
			deliverErr = errors.New("its session is gone")
		}
		if deliverErr == nil {
			replyStatus = "queued"
		}
	}
	return m.updateMessage(id, func(x *AgentMessage) {
		x.ReplyTo = replyTo
		if x.ReplyStatus == "sending" {
			x.ReplyStatus = replyStatus
		}
	})
}

// answerDestination: the sender's session, unless it is gone, archived or
// an earlier topic of a continuous assistant (then that assistant).
func (m *Manager) answerDestination(v AgentMessage) (session, dir string) {
	s, ok := m.sessionNow(v.From)
	if ok && !s.Archived {
		if a, isA := m.assistantAt(s.Cwd); isA && a.Sessions == "continuous" && a.Current != "" && a.Current != s.ID {
			return "", a.Dir
		}
		return s.ID, ""
	}
	if v.FromDir != "" {
		for _, a := range m.Assistants() {
			if a.Dir == v.FromDir && a.Enabled {
				return "", a.Dir
			}
		}
	}
	return "", ""
}

// AgentMessageNow is a message as it stands, with whether it waits in a
// queue the user paused.
func (m *Manager) AgentMessageNow(id string) (AgentMessage, error) {
	v, err := m.store.message(id)
	if err != nil {
		return v, err
	}
	if v.Status == "queued" && v.ToSession != "" {
		m.mu.Lock()
		if r := m.find(v.ToSession); r != nil && r.queuePaused {
			v.Held = true
		}
		m.mu.Unlock()
	}
	return v, nil
}

// PendingAsks are the asks a session sent that wait for an answer (the
// page shows them with the session's background work).
func (m *Manager) PendingAsks(session string) []AgentMessage {
	list, _ := m.store.messagesWhere(`sender=? AND json_extract(data,'$.kind')='ask' AND json_extract(data,'$.status') IN ('queued','working')`, session)
	return list
}

// recoverMessages after a start: what was queued is sent again (queues
// live in memory); an ask a turn was handling when the workbench stopped
// is not done again: its sender is told.
func (m *Manager) recoverMessages() {
	since := time.Now().Add(-7 * 24 * time.Hour).UTC().Format(time.RFC3339Nano)
	// Only what was left before this start: newer messages are on their way.
	started := m.started.UTC().Format(time.RFC3339Nano)
	list, err := m.store.messagesWhere(`created>? AND created<? AND (json_extract(data,'$.status') IN ('queued','working') OR json_extract(data,'$.replyStatus') IN ('queued','sending'))`, since, started)
	if err != nil {
		return
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Created < list[j].Created })
	for _, v := range list {
		switch {
		case v.ReplyStatus == "queued" || v.ReplyStatus == "sending":
			m.updateMessage(v.ID, func(x *AgentMessage) { x.ReplyStatus = "" })
			m.sendAnswer(v.ID, v.ToSession, v.Reply, v.Status)
		case v.Status == "queued":
			t, err := m.messageTarget(v.To)
			if err != nil {
				m.sendAnswer(v.ID, v.ToSession, fmt.Sprintf("(Workbench: not delivered after a restart: %v.)", err), "failed")
				continue
			}
			m.deliverMessage(v, t)
		case v.Status == "working" && v.Kind == "ask":
			m.sendAnswer(v.ID, v.ToSession, "(Workbench: Agent Workbench restarted while this was being worked on, so it may be half done. Its session is "+shortID(v.ToSession)+": check there, then ask again if needed.)", "failed")
		case v.Status == "working":
			m.updateMessage(v.ID, func(x *AgentMessage) { x.Status = "told" })
		}
	}
}

// shortID is a session's short name: the start of its own id, after the
// agent's "claude:" or "codex:" (a target agents and "%" accept).
func shortID(id string) string {
	own := id[strings.Index(id, ":")+1:]
	if len(own) > 8 {
		return own[:8]
	}
	return own
}

// MessageTarget is one an agent can send to (agent-workbench sessions).
type MessageTarget struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"` // assistant | session
	Name    string `json:"name"`
	Detail  string `json:"detail,omitempty"`
	Agent   string `json:"agent,omitempty"`
	Status  string `json:"status,omitempty"`
	Updated string `json:"updated,omitempty"`
}

// AgentTargets lists the assistants and the latest sessions (all with all).
func (m *Manager) AgentTargets(all bool) ([]MessageTarget, error) {
	var out []MessageTarget
	for _, a := range m.Assistants() {
		if !a.Enabled || a.Error != "" {
			continue
		}
		detail := "a new session per message"
		if a.Sessions == "continuous" {
			detail = "one ongoing conversation"
		}
		out = append(out, MessageTarget{ID: a.Dir, Kind: "assistant", Name: a.Name, Detail: detail, Agent: a.Agent})
	}
	list, err := m.NativeList()
	if err != nil {
		return out, err
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Updated > list[j].Updated })
	n := 0
	for _, s := range list {
		if s.Archived || s.ParentID != "" {
			continue
		}
		if !all && n >= 30 {
			break
		}
		n++
		detail := s.Workspace
		if a, ok := m.assistantAt(s.Cwd); ok {
			detail = a.Name
		}
		out = append(out, MessageTarget{ID: s.ID, Kind: "session", Name: s.Title, Detail: detail, Agent: s.Agent, Status: s.Status, Updated: s.Updated})
	}
	return out, nil
}

// userFromPrefix starts a message the user sent with "%name" from another
// session (web/src/composer/targets.ts).
const userFromPrefix = "[From the user, sent from "

// messageTitleOf names a session an agent's message starts: who sent it
// and the message's first line ("" for other text).
func messageTitleOf(text string) string {
	var who, rest string
	switch {
	case strings.HasPrefix(text, agentMessagePrefix):
		head, body, ok := strings.Cut(strings.TrimPrefix(text, agentMessagePrefix), "]\n\n")
		if !ok {
			return ""
		}
		who, _, _ = strings.Cut(head, " · message ")
		rest = "From " + who + ": " + body
	case strings.HasPrefix(text, userFromPrefix):
		// The user's "%name" message from another session (the page).
		head, body, ok := strings.Cut(strings.TrimPrefix(text, userFromPrefix), "]\n\n")
		if !ok {
			return ""
		}
		rest = strings.Trim(head, `"`) + " → " + body
	case strings.HasPrefix(text, "[Reply from "):
		head, body, ok := strings.Cut(strings.TrimPrefix(text, "[Reply from "), "]\n\n")
		if !ok {
			return ""
		}
		who, _, _ = strings.Cut(head, " · session ")
		rest = "Answer from " + who + ": " + body
	default:
		return ""
	}
	line, _, _ := strings.Cut(rest, "\n")
	if r := []rune(line); len(r) > 80 {
		line = string(r[:80]) + "…"
	}
	return line
}
