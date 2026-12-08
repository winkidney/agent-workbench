package workbench

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrivateWordsMatchWholeLatinWordsAndAnyCJK(t *testing.T) {
	re := privatePattern([]string{"zqtool", "acme.example", "甲乙丙", "/home/someone/"})
	l := privateList{re: re}
	for text, want := range map[string]string{
		"Use ZQTOOL proxy":        "ZQTOOL",
		"azqtoolkit and zqtool_x": "",
		"频道丁甲乙丙丁":                 "甲乙丙",
		"mail acme.example today": "acme.example",
		"see /home/someone/x":     "/home/someone/",
		"nothing here":            "",
	} {
		if got := l.find(text); got != want {
			t.Errorf("find(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestMossExportStopsAtPrivateWords(t *testing.T) {
	m, _ := fixture(t)
	if _, err := m.setUp(filepath.Join(t.TempDir(), "assistants"), "claude", "", "en"); err != nil {
		t.Fatal(err)
	}
	root := m.assistantsRoot()
	repo := t.TempDir()
	base := filepath.Join(repo, "internal", "workbench", "assistant")
	for _, src := range mossFiles {
		writeToml(t, filepath.Join(base, filepath.FromSlash(src)), string(mossFile(src)))
	}
	os.MkdirAll(filepath.Join(root, "shared", "machines"), 0o755)
	os.WriteFile(filepath.Join(root, "shared", "private-terms.txt"), []byte("# mine\nacme-gw.example\n"), 0o644)
	os.WriteFile(filepath.Join(root, "shared", "machines", "host-gw4.md"), []byte("# host-gw4\n"), 0o644)
	procedure := filepath.Join(root, "main", "AGENTS.md")
	for _, leak := range []string{"- Work at Acme-gw.example stays private.\n", "- On host-gw4 use the GPU.\n"} {
		os.WriteFile(procedure, append(mossFile("moss/AGENTS.md"), leak...), 0o644)
		_, err := ExportMoss(root, repo)
		if err == nil || !strings.Contains(err.Error(), "private words") {
			t.Fatalf("exported %q: %v", leak, err)
		}
		if b, _ := os.ReadFile(filepath.Join(base, "moss", "AGENTS.md")); strings.Contains(string(b), leak) {
			t.Fatal("the private line reached the checkout")
		}
	}
	os.WriteFile(procedure, append(mossFile("moss/AGENTS.md"), "- Answer briefly.\n"...), 0o644)
	if changed, err := ExportMoss(root, repo); err != nil || len(changed) != 1 {
		t.Fatalf("a generic change: %v %v", changed, err)
	}
}

func TestGlobalRulesAreCopiedOnlyWhereAsked(t *testing.T) {
	root, home := t.TempDir(), t.TempDir()
	os.MkdirAll(filepath.Join(root, "shared", "agents"), 0o755)
	os.WriteFile(filepath.Join(root, "shared", "agents", "AGENTS.md"), []byte("# Rules\n\n- one\n"), 0o644)
	agents := filepath.Join(home, ".agents", "AGENTS.md")
	os.MkdirAll(filepath.Dir(agents), 0o755)
	// No markers: left alone.
	os.WriteFile(agents, []byte("# Mine\n"), 0o644)
	if err := copyGlobalRules(root, home); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(agents); string(b) != "# Mine\n" {
		t.Fatalf("changed unasked:\n%s", b)
	}
	// Markers: the copy goes between them; what another program wrote stays.
	os.WriteFile(agents, []byte("# Mine\n\n<!-- assistants:global-rules:begin -->\n<!-- assistants:global-rules:end -->\n\n- added by a tool\n"), 0o644)
	if err := copyGlobalRules(root, home); err != nil {
		t.Fatal(err)
	}
	want := "# Mine\n\n" + globalCopyStart + "\n# Rules\n\n- one\n" + globalCopyEnd + "\n\n- added by a tool\n"
	if b, _ := os.ReadFile(agents); string(b) != want {
		t.Fatalf("copy:\n%s", b)
	}
	// A change in the repository follows; the repository file is never written.
	os.WriteFile(filepath.Join(root, "shared", "agents", "AGENTS.md"), []byte("# Rules\n\n- two\n"), 0o644)
	copyGlobalRules(root, home)
	if b, _ := os.ReadFile(agents); !strings.Contains(string(b), "- two") || strings.Contains(string(b), "- one") {
		t.Fatalf("after a change:\n%s", b)
	}
	// Through a link (Codex's file pointing at the agents' one).
	codex := filepath.Join(home, ".codex", "AGENTS.md")
	os.MkdirAll(filepath.Dir(codex), 0o755)
	os.Symlink(agents, codex)
	if b, _ := os.ReadFile(codex); !strings.Contains(string(b), "- two") {
		t.Fatal("the link does not see the copy")
	}
}
