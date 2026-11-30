package workbench

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestLocksAreReadFromProc(t *testing.T) {
	text := "1: FLOCK  ADVISORY  WRITE 4242 00:17:1001 0 EOF\n" +
		"2: POSIX  ADVISORY  WRITE 99 00:17:1002 0 EOF\n" +
		"3: FLOCK  ADVISORY  READ 77 00:17:1003 0 EOF\n" +
		"4: FLOCK  ADVISORY  WRITE 4343 fd:01:1004 0 EOF\n"
	got := parseLocks(text)
	if len(got) != 2 || len(got[1001]) != 1 || got[1001][0] != 4242 || got[1004][0] != 4343 {
		t.Fatalf("%v", got)
	}
}

// The helper process holds flocks on the files named in AW_FLOCK_FILES
// until it is ended, as a terminal codex holds its thread.
func TestHelperHoldsFlocks(t *testing.T) {
	files := os.Getenv("AW_FLOCK_FILES")
	if files == "" {
		t.Skip("helper process only")
	}
	for _, f := range strings.Split(files, ",") {
		h, err := os.OpenFile(f, os.O_CREATE|os.O_RDWR, 0o600)
		if err != nil {
			os.Exit(2)
		}
		if syscall.Flock(int(h.Fd()), syscall.LOCK_EX) != nil {
			os.Exit(3)
		}
	}
	os.Stdout.WriteString("held\n")
	time.Sleep(time.Minute)
	os.Exit(0)
}

// A program that holds only this session is ended, and the session is free
// to continue here; one that holds others too is named, not ended.
func TestEndingWhatHoldsASession(t *testing.T) {
	m, _ := fixture(t)
	m.catalog.CodexHome = t.TempDir()
	locks := filepath.Join(m.catalog.CodexHome, "thread-writer-locks")
	os.MkdirAll(locks, 0o700)
	session := func(native string) string {
		s, _ := m.Create("codex", t.TempDir(), native)
		m.mu.Lock()
		m.sessions[s.ID].session.NativeID = native
		m.mu.Unlock()
		return s.ID
	}
	hold := func(threads ...string) *exec.Cmd {
		var files []string
		for _, th := range threads {
			files = append(files, filepath.Join(locks, th+".lock"))
		}
		cmd := exec.Command(os.Args[0], "-test.run=^TestHelperHoldsFlocks$")
		cmd.Env = append(os.Environ(), "AW_FLOCK_FILES="+strings.Join(files, ","))
		out, _ := cmd.StdoutPipe()
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
		buf := make([]byte, 5)
		if _, err := out.Read(buf); err != nil {
			t.Fatal(err)
		}
		return cmd
	}

	one := session("t-one")
	cmd := hold("t-one")
	h, err := m.SessionHolder(one)
	if err != nil || h.Kind != "process" || h.PID != cmd.Process.Pid || !h.CanEnd {
		t.Fatalf("holder: %+v %v", h, err)
	}
	done, err := m.EndElsewhere(one, h.PID)
	if err != nil || done.Kind != "none" {
		t.Fatalf("end: %+v %v", done, err)
	}
	m.mu.Lock()
	s := m.find(one).session
	m.mu.Unlock()
	if m.catalog.Busy(s) {
		t.Fatal("still held")
	}

	two := session("t-two")
	hold("t-two", "t-three")
	h, _ = m.SessionHolder(two)
	if h.Kind != "shared" || h.CanEnd || !strings.Contains(h.Message, "other sessions") {
		t.Fatalf("shared: %+v", h)
	}
	if _, err := m.EndElsewhere(two, 0); !errors.Is(err, errHeldElsewhere) {
		t.Fatalf("a shared holder was ended: %v", err)
	}

	// A terminal codex that opened it through the shared service is
	// ended; the service then lets the session go.
	three := session("t-four")
	service := hold("t-four", "t-five")
	// A program named codex, as a terminal codex is.
	codexBin := filepath.Join(t.TempDir(), "codex")
	if b, err := os.ReadFile(os.Args[0]); err != nil || os.WriteFile(codexBin, b, 0o700) != nil {
		t.Fatal("copy the test binary")
	}
	client := exec.Command(codexBin, "-test.run=^TestHelperHoldsFlocks$", "resume", "t-four")
	// It stays up, as a terminal codex does, on a lock of its own.
	client.Env = append(os.Environ(), "AW_FLOCK_FILES="+filepath.Join(t.TempDir(), "client.lock"))
	ready, _ := client.StdoutPipe()
	if err := client.Start(); err != nil {
		t.Fatal(err)
	}
	if _, err := ready.Read(make([]byte, 5)); err != nil {
		t.Fatal(err)
	}
	// Reaped by the cleanup; ended, it is a zombie with no command line.
	t.Cleanup(func() { _ = client.Process.Kill(); _ = client.Wait() })
	h, _ = m.SessionHolder(three)
	if h.Kind != "client" || len(h.Clients) != 1 || h.Clients[0] != client.Process.Pid || !h.CanEnd {
		t.Fatalf("client: %+v", h)
	}
	go func() {
		// The service unloads the thread once its client is gone.
		for processAlive(client.Process.Pid) && len(processArgs(client.Process.Pid)) > 0 {
			time.Sleep(20 * time.Millisecond)
		}
		_ = service.Process.Kill()
	}()
	if done, err := m.EndElsewhere(three, h.PID); err != nil || done.Kind != "none" {
		t.Fatalf("end client: %+v %v", done, err)
	}

	free := session("t-free")
	if h, _ := m.SessionHolder(free); h.Kind != "none" {
		t.Fatalf("free: %+v", h)
	}
}
