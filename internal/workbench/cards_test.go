package workbench

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const translatedCard = `name = "Notes"
agent = "claude"
description = "Keeps your notes."
capabilities = ["Writes notes", "Finds notes"]
examples = ["Note this down"]

[translations."zh-Hans"]
name = "笔记"
description = "帮你记笔记。"
examples = ["记一下"]
`

func cardFixture(t *testing.T) (*Manager, string) {
	t.Helper()
	m, _ := fixture(t)
	if _, err := m.setUp(filepath.Join(t.TempDir(), "assistants"), "claude", "", "en"); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(m.assistantsRoot(), "notes")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "assistant.toml"), []byte(translatedCard), 0o644); err != nil {
		t.Fatal(err)
	}
	m.assistantsChanged()
	return m, dir
}

func notesCard(t *testing.T, m *Manager) Assistant {
	t.Helper()
	for _, a := range m.Assistants() {
		if a.Dir == "notes" {
			if a.Error != "" {
				t.Fatal(a.Error)
			}
			return a
		}
	}
	t.Fatal("notes is missing")
	return Assistant{}
}

func TestCardsShowTheirTranslationAndFallBackToEnglish(t *testing.T) {
	m, _ := cardFixture(t)
	if a := notesCard(t, m); a.Name != "Notes" || a.Description != "Keeps your notes." || a.Examples[0] != "Note this down" {
		t.Fatalf("English card: %+v", a)
	}
	if err := m.SetLanguage("zh-Hans"); err != nil {
		t.Fatal(err)
	}
	a := notesCard(t, m)
	if a.Name != "笔记" || a.Description != "帮你记笔记。" || !reflect.DeepEqual(a.Examples, []string{"记一下"}) {
		t.Fatalf("translated card: %+v", a)
	}
	// Left out of the translation: English.
	if !reflect.DeepEqual(a.Capabilities, []string{"Writes notes", "Finds notes"}) {
		t.Fatalf("capabilities did not fall back: %v", a.Capabilities)
	}
	// No translation in this language: English.
	if err := m.SetLanguage("zh-Hant"); err != nil {
		t.Fatal(err)
	}
	if a := notesCard(t, m); a.Name != "Notes" {
		t.Fatalf("zh-Hant without a translation: %+v", a)
	}
}

func TestOwnersCardWinsOverTranslation(t *testing.T) {
	own := "我自己的说明。"
	m, dir := cardFixture(t)
	if err := m.SetLanguage("zh-Hans"); err != nil {
		t.Fatal(err)
	}
	if _, err := m.PatchAssistant("notes", AssistantPatch{Description: &own}); err != nil {
		t.Fatal(err)
	}
	// The author's file keeps its English and its translation.
	data, _ := os.ReadFile(filepath.Join(dir, "assistant.toml"))
	if string(data) != translatedCard {
		t.Fatalf("assistant.toml changed:\n%s", data)
	}
	if a := notesCard(t, m); a.Description != "我自己的说明。" {
		t.Fatalf("owner's description: %q", a.Description)
	}
	if err := m.SetLanguage("en"); err != nil {
		t.Fatal(err)
	}
	if a := notesCard(t, m); a.Description != "我自己的说明。" {
		t.Fatalf("owner's description in English: %q", a.Description)
	}
}

func TestTranslationsAreChecked(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "assistant.toml")
	for _, c := range []struct{ extra, want string }{
		{"[translations.fr]\nname = \"Notes\"\n", "not zh-Hans or zh-Hant"},
		{"[translations.en]\nname = \"Notes\"\n", "not zh-Hans or zh-Hant"},
		{"[translations.\"zh-Hant\"]\ndescription = \"一\\n二\"\n", "translations.zh-Hant.description"},
		{"[translations.\"zh-Hant\"]\nname = \"  \"\n", "translations.zh-Hant.name is blank"},
		// The English card is checked though a translation covers it.
		{"description = \"a\\nb\"\n[translations.\"zh-Hans\"]\ndescription = \"一\"\n", "description: one line"},
	} {
		os.WriteFile(p, []byte("name = \"Notes\"\nagent = \"claude\"\n"+c.extra), 0o644)
		if _, err := readAssistant(p); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q: %v", c.extra, err)
		}
	}
}

func TestLocaleLanguage(t *testing.T) {
	for in, want := range map[string]string{
		"zh-CN": "zh-Hans", "zh_CN.UTF-8": "zh-Hans", "zh": "zh-Hans", "zh-SG": "zh-Hans",
		"zh-TW": "zh-Hant", "zh_HK.UTF-8": "zh-Hant", "zh-MO": "zh-Hant", "zh-Hant-CN": "zh-Hant",
		"en-US": "en", "ja-JP": "en", "": "en", "zhx": "en",
	} {
		if got := localeLanguage(in); got != want {
			t.Errorf("localeLanguage(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLanguageBeforeAndAfterSetUp(t *testing.T) {
	t.Setenv("LANGUAGE", "")
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "zh_TW.UTF-8")
	m, _ := fixture(t)
	if got := m.language(); got != "zh-Hant" {
		t.Fatalf("before set up: %q", got)
	}
	// Set up before the language was saved: as it was then.
	m.store.setting("assistants", assistantsSetting{Root: t.TempDir()})
	if got := m.language(); got != "zh-Hans" {
		t.Fatalf("legacy set up: %q", got)
	}
	m.store.setting("assistants", assistantsSetting{Root: t.TempDir(), Language: "en"})
	if got := m.language(); got != "en" {
		t.Fatalf("saved: %q", got)
	}
}

func TestEmptyTranslatedListsStayEnglish(t *testing.T) {
	f := AssistantFile{Capabilities: []string{"Writes"}, Examples: []string{"Note"}, Translations: map[string]CardText{"zh-Hans": {Capabilities: []string{}, Examples: []string{"记"}}}}
	f.translate("zh-Hans")
	if !reflect.DeepEqual(f.Capabilities, []string{"Writes"}) || !reflect.DeepEqual(f.Examples, []string{"记"}) {
		t.Fatalf("%+v", f)
	}
}

func TestSetUpKeepsTheLanguageAlreadyChosen(t *testing.T) {
	t.Setenv("LANGUAGE", "")
	t.Setenv("LC_ALL", "en_US.UTF-8")
	// A clone whose rules name a language: that one, not this computer's.
	m, _ := fixture(t)
	root := filepath.Join(t.TempDir(), "assistants")
	os.MkdirAll(root, 0o755)
	os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte("# Rules\r\n\r\n"+languageLine("zh-Hant")+"\r\n"), 0o644)
	if _, err := m.setUp(root, "claude", "", ""); err != nil {
		t.Fatal(err)
	}
	if got := m.language(); got != "zh-Hant" {
		t.Fatalf("clone: %q", got)
	}
	// Set up again without a language: the saved one stays.
	m2, _ := fixture(t)
	if _, err := m2.setUp(filepath.Join(t.TempDir(), "a"), "claude", "", "zh-Hans"); err != nil {
		t.Fatal(err)
	}
	if _, err := m2.setUp(m2.assistantsRoot(), "claude", "", ""); err != nil {
		t.Fatal(err)
	}
	if got := m2.language(); got != "zh-Hans" {
		t.Fatalf("set up again: %q", got)
	}
}

func TestBlocksTakeTheLineEndsOfTheirFile(t *testing.T) {
	if got := endsLike("a\nb\n", "x\r\ny\r\n"); got != "x\ny\n" {
		t.Fatalf("into LF: %q", got)
	}
	if got := endsLike("a\r\nb\r\n", "x\ny\n"); got != "x\r\ny\r\n" {
		t.Fatalf("into CRLF: %q", got)
	}
}

func TestSystemLanguage(t *testing.T) {
	for _, c := range []struct{ language, all, lang, want string }{
		{"zh_TW:en", "", "en_US.UTF-8", "zh-Hant"},
		{"", "C", "zh_CN.UTF-8", "en"},
		{"", "", "zh_CN.UTF-8", "zh-Hans"},
		{"", "", "", "en"},
	} {
		t.Setenv("LANGUAGE", c.language)
		t.Setenv("LC_ALL", c.all)
		t.Setenv("LC_MESSAGES", "")
		t.Setenv("LANG", c.lang)
		if got := systemLanguage(); got != c.want {
			t.Errorf("%+v: %q", c, got)
		}
	}
}
