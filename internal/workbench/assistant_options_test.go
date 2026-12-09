package workbench

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestAssistantOptions(t *testing.T) {
	m, _ := fixture(t)
	root := t.TempDir()
	_ = m.store.setting("assistants", assistantsSetting{Root: root})
	path := filepath.Join(root, "cr", "assistant.toml")
	writeToml(t, path, "name = \"CR\"\nagent = \"claude\"\n\n# Its routines.\n[[routines]]\nname = \"Check\"\nevery = \"1h\"\nmessage = \"Check.\"\n")
	m.assistantsChanged()
	a, _ := m.assistant("cr")
	// Without a table: Settings → Agents, as for any new session.
	_ = m.store.setting("defaults:claude", Options{Model: "opus", Effort: "high"})
	if o := m.assistantOptions(a); o.Model != "opus" || o.Effort != "high" || o.Permissions != "auto" {
		t.Fatalf("defaults: %+v", o)
	}
	a, err := m.PatchAssistant("cr", AssistantPatch{Options: map[string]AgentOptions{"claude": {Model: "sonnet"}, "codex": {Effort: "low"}}})
	if err != nil || a.Options["claude"].Model != "sonnet" || a.Options["codex"].Effort != "low" {
		t.Fatalf("patched: %+v %v", a, err)
	}
	// The owner's settings: in settings.toml; assistant.toml is left as its
	// author wrote it.
	before, _ := os.ReadFile(path)
	b, _ := os.ReadFile(filepath.Join(filepath.Dir(path), "settings.toml"))
	if !strings.Contains(string(b), "[options.claude]\nmodel = \"sonnet\"\n") || !strings.Contains(string(b), "[options.codex]\neffort = \"low\"\n") {
		t.Fatalf("settings.toml:\n%s", b)
	}
	if after, _ := os.ReadFile(path); string(after) != string(before) {
		t.Fatalf("assistant.toml changed:\n%s", after)
	}
	// Its table first, the saved defaults for what it leaves out.
	if o := m.assistantOptions(a); o.Model != "sonnet" || o.Effort != "high" {
		t.Fatalf("resolved: %+v", o)
	}
	// The whole table is replaced; an empty one goes.
	if a, err = m.PatchAssistant("cr", AssistantPatch{Options: map[string]AgentOptions{"claude": {Model: "opus", Effort: "max"}, "codex": {}}}); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(filepath.Join(filepath.Dir(path), "settings.toml"))
	if strings.Count(string(b), "[options.claude]") != 1 || strings.Contains(string(b), "[options.codex]") || !strings.Contains(string(b), "effort = \"max\"") {
		t.Fatalf("replaced:\n%s", b)
	}
	if o := m.assistantOptions(a); o.Model != "opus" || o.Effort != "max" {
		t.Fatalf("after replace: %+v", o)
	}
	// Bad values are refused and leave the file.
	if _, err := m.PatchAssistant("cr", AssistantPatch{Options: map[string]AgentOptions{"claude": {Model: "a\"b"}}}); err == nil {
		t.Fatal("a quote in a model was accepted")
	}
	for _, bad := range []string{"[options.gemini]\nmodel = \"x\"\n", "[options.claude]\nspeed = \"fast\"\n"} {
		writeToml(t, filepath.Join(root, "bad", "assistant.toml"), "name = \"Bad\"\nagent = \"claude\"\n"+bad)
		if _, err := readAssistant(filepath.Join(root, "bad", "assistant.toml")); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	// A file with no tables gets it at the end.
	if got := setOptionsTable("name = \"x\"\n", "codex", AgentOptions{Model: "m"}); got != "name = \"x\"\n\n[options.codex]\nmodel = \"m\"\n" {
		t.Fatalf("no tables: %q", got)
	}
	// Background runs take the model and effort only.
	if got := backgroundModel("claude", Options{Model: "opus", Effort: "high", Permissions: "bypassPermissions"}); !slices.Equal(got, []string{"--model", "opus", "--effort", "high"}) {
		t.Fatalf("claude: %q", got)
	}
	if got := backgroundModel("codex", Options{Model: "gpt", Effort: "low", Mode: "plan"}); !slices.Equal(got, []string{"-m", "gpt", "-c", `model_reasoning_effort="low"`}) {
		t.Fatalf("codex: %q", got)
	}
}

// A request may start its session on another agent than the assistant's
// default: that agent's table and saved defaults, and only an agent its
// author made it for.
func TestAssistantChosenAgent(t *testing.T) {
	m, _ := fixture(t)
	root := t.TempDir()
	_ = m.store.setting("assistants", assistantsSetting{Root: root})
	writeToml(t, filepath.Join(root, "cr", "assistant.toml"), "name = \"CR\"\nagent = \"claude\"\n\n[options.claude]\nmodel = \"opus\"\n\n[options.codex]\neffort = \"low\"\n")
	writeToml(t, filepath.Join(root, "only", "assistant.toml"), "name = \"Only\"\nagent = \"claude\"\nagents = [\"claude\"]\n")
	m.assistantsChanged()
	_ = m.store.setting("defaults:codex", Options{Model: "gpt-x", Effort: "high"})
	a, _ := m.assistant("cr")
	for _, chosen := range []string{"", "claude"} {
		if got, err := assistantAgent(a, chosen); err != nil || got != "claude" {
			t.Fatalf("%q: %q %v", chosen, got, err)
		}
	}
	got, err := assistantAgent(a, "codex")
	if err != nil || got != "codex" {
		t.Fatalf("codex: %q %v", got, err)
	}
	if o := m.assistantOptionsFor(a, "codex"); o.Model != "gpt-x" || o.Effort != "low" {
		t.Fatalf("codex options: %+v", o)
	}
	if _, err := assistantAgent(a, "gemini"); err == nil {
		t.Fatal("an unknown agent was accepted")
	}
	only, _ := m.assistant("only")
	if _, err := assistantAgent(only, "codex"); err == nil || !strings.Contains(err.Error(), "made it for claude") {
		t.Fatalf("author's agents: %v", err)
	}
	if _, _, err := m.AssistantMessageWith("only", "hi", nil, "", "codex", nil); err == nil {
		t.Fatal("a message started an agent its author did not list")
	}
}
