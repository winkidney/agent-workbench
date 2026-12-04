package workbench

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// snippetsServer: a server whose repository of assistants is a bare folder.
func snippetsServer(t *testing.T) (*Server, *Manager, string) {
	t.Helper()
	s, m := authServer(t)
	root := realTempDir(t)
	if err := m.store.setting("assistants", assistantsSetting{Root: root}); err != nil {
		t.Fatal(err)
	}
	return s, m, root
}

func TestSnippetsAreCreatedAndSavedOverTheVersionRead(t *testing.T) {
	_, m, root := snippetsServer(t)
	text, stamp, exists, err := m.ReadSnippets()
	if err != nil || exists || stamp != "" || text != snippetsTemplate {
		t.Fatalf("missing file: %q %q %v %v", text, stamp, exists, err)
	}
	if _, err := m.WriteSnippets("# Snippets\n", ""); !errors.Is(err, errSnippetsChanged) {
		t.Fatalf("saved a missing file without \"new\": %v", err)
	}
	first, err := m.WriteSnippets("# Snippets\n\n## a\nhello\n", "new")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(root, "shared", "wiki", "snippets.md"))
	if string(b) != "# Snippets\n\n## a\nhello\n" {
		t.Fatalf("file: %q", b)
	}
	if _, err := m.WriteSnippets("again", "new"); !errors.Is(err, errSnippetsChanged) {
		t.Fatalf("created twice: %v", err)
	}
	if _, err := m.WriteSnippets("stale", "1:1"); !errors.Is(err, errSnippetsChanged) {
		t.Fatalf("saved over a stale stamp: %v", err)
	}
	second, err := m.WriteSnippets("## b\nworld, longer\n", first)
	if err != nil || second == first {
		t.Fatalf("save: %q %v", second, err)
	}
	text, stamp, exists, err = m.ReadSnippets()
	if err != nil || !exists || stamp != second || text != "## b\nworld, longer\n" {
		t.Fatalf("read back: %q %q %v %v", text, stamp, exists, err)
	}
	if _, err := m.WriteSnippets("caf\xe9", second); !errors.Is(err, errNotText) {
		t.Fatalf("saved non-UTF-8: %v", err)
	}
	if _, err := m.WriteSnippets(strings.Repeat("a", textEditMax+1), second); !errors.Is(err, errTooLarge) {
		t.Fatalf("saved over 1 MB: %v", err)
	}
}

func TestSnippetsNeedAssistantsAndStayInTheirRepository(t *testing.T) {
	posixOnly(t)
	m, _ := fixture(t)
	if _, _, _, err := m.ReadSnippets(); !errors.Is(err, errNoAssistants) {
		t.Fatalf("no assistants: %v", err)
	}

	// The file is a link out of the repository.
	_, m, root := snippetsServer(t)
	outside := filepath.Join(realTempDir(t), "secret.md")
	_ = os.WriteFile(outside, []byte("secret"), 0o600)
	wiki := filepath.Join(root, "shared", "wiki")
	_ = os.MkdirAll(wiki, 0o755)
	if err := os.Symlink(outside, filepath.Join(wiki, "snippets.md")); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := m.ReadSnippets(); !errors.Is(err, errSnippetsOutside) {
		t.Fatalf("read through a link out: %v", err)
	}
	if _, err := m.WriteSnippets("x", "new"); !errors.Is(err, errSnippetsOutside) {
		t.Fatalf("wrote through a link out: %v", err)
	}

	// A link that leads nowhere is not created through.
	_ = os.Remove(filepath.Join(wiki, "snippets.md"))
	gone := filepath.Join(realTempDir(t), "made.md")
	_ = os.Symlink(gone, filepath.Join(wiki, "snippets.md"))
	if _, err := m.WriteSnippets("x", "new"); err == nil {
		t.Fatal("created through a dangling link")
	}
	if _, err := os.Stat(gone); err == nil {
		t.Fatal("a file was made outside")
	}

	// The wiki folder itself leads out.
	_, m, root = snippetsServer(t)
	away := realTempDir(t)
	_ = os.MkdirAll(filepath.Join(root, "shared"), 0o755)
	_ = os.Symlink(away, filepath.Join(root, "shared", "wiki"))
	if _, err := m.WriteSnippets("x", "new"); !errors.Is(err, errSnippetsOutside) {
		t.Fatalf("wrote into a folder out: %v", err)
	}
	if _, err := os.Stat(filepath.Join(away, "snippets.md")); err == nil {
		t.Fatal("a file was made outside")
	}

	// shared leads out, and wiki is not there yet: nothing is made on the
	// way out either.
	_, m, root = snippetsServer(t)
	away = realTempDir(t)
	_ = os.Symlink(away, filepath.Join(root, "shared"))
	if _, err := m.WriteSnippets("x", "new"); !errors.Is(err, errSnippetsOutside) {
		t.Fatalf("wrote through shared leading out: %v", err)
	}
	if _, err := os.Stat(filepath.Join(away, "wiki")); err == nil {
		t.Fatal("a folder was made outside")
	}
	// A dangling shared link is not created through.
	_, m, root = snippetsServer(t)
	_ = os.Symlink(filepath.Join(realTempDir(t), "gone"), filepath.Join(root, "shared"))
	if _, err := m.WriteSnippets("x", "new"); !errors.Is(err, errSnippetsOutside) {
		t.Fatalf("wrote through a dangling shared: %v", err)
	}

	// Neither shared nor wiki there yet: both are made in the repository.
	_, m, root = snippetsServer(t)
	if _, err := m.WriteSnippets("## a\nb\n", "new"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "shared", "wiki", "snippets.md")); err != nil {
		t.Fatal(err)
	}
}

func TestSnippetsAPI(t *testing.T) {
	s, _, root := snippetsServer(t)
	get := func() (int, map[string]any) {
		w := request(t, s, s.Host, "GET", "/api/snippets", "", nil)
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("cache: %q", w.Header().Get("Cache-Control"))
		}
		var v map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &v)
		return w.Code, v
	}
	code, v := get()
	if code != 200 || v["exists"] != false || v["stamp"] != "" || v["path"] != "shared/wiki/snippets.md" || v["text"] != snippetsTemplate {
		t.Fatalf("GET missing: %d %v", code, v)
	}
	w := request(t, s, s.Host, "PUT", "/api/snippets?stamp=new", "## a\nhello\n", nil)
	if w.Code != 200 {
		t.Fatalf("PUT new: %d %s", w.Code, w.Body.String())
	}
	var saved struct{ Stamp string }
	_ = json.Unmarshal(w.Body.Bytes(), &saved)
	code, v = get()
	if code != 200 || v["exists"] != true || v["stamp"] != saved.Stamp || v["text"] != "## a\nhello\n" {
		t.Fatalf("GET saved: %d %v", code, v)
	}
	w = request(t, s, s.Host, "PUT", "/api/snippets?stamp=1:1", "lost", nil)
	var conflict map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &conflict)
	if w.Code != 409 || conflict["error"] != "changed" || conflict["stamp"] != saved.Stamp {
		t.Fatalf("PUT stale: %d %s", w.Code, w.Body.String())
	}
	if w := request(t, s, s.Host, "PUT", "/api/snippets?stamp="+saved.Stamp, "caf\xe9", nil); w.Code != 415 {
		t.Fatalf("PUT non-UTF-8: %d", w.Code)
	}
	if w := request(t, s, s.Host, "PUT", "/api/snippets?stamp="+saved.Stamp, strings.Repeat("a", textEditMax+1), nil); w.Code != 413 {
		t.Fatalf("PUT over 1 MB: %d", w.Code)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "shared", "wiki", "snippets.md")); string(b) != "## a\nhello\n" {
		t.Fatalf("file after refused saves: %q", b)
	}

	s, _ = authServer(t)
	if w := request(t, s, s.Host, "GET", "/api/snippets", "", nil); w.Code != 404 {
		t.Fatalf("GET without assistants: %d", w.Code)
	}
}
