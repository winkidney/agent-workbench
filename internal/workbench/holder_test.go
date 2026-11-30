package workbench

import "testing"

// A holder is named by its command line; app-servers are shared.
func TestHoldersAreNamed(t *testing.T) {
	for _, c := range []struct {
		args   []string
		want   string
		shared bool
	}{
		{[]string{"/usr/bin/codex", "resume", "x"}, "Codex in a terminal (pid 7)", false},
		{[]string{"/usr/bin/codex", "exec", "fix it"}, "A codex exec run (pid 7)", false},
		{[]string{"/opt/codex", "app-server", "--listen", "unix://", "--managed-daemon"}, "The Codex app's background service (pid 7)", true},
		{[]string{"/opt/codex", "app-server"}, "A Codex app-server, from an editor or another app (pid 7)", true},
		{[]string{"node", "/usr/lib/claude/cli.js"}, "Claude Code (pid 7)", false},
		{nil, "A program (pid 7)", false},
	} {
		if got := describeHolder(c.args, 7); got != c.want {
			t.Errorf("%v: %q", c.args, got)
		}
		if isAppServer(c.args) != c.shared {
			t.Errorf("%v: shared %v", c.args, !c.shared)
		}
	}
}
