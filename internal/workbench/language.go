package workbench

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// The language assistants write to the user in (docs/architecture.md#moss-and-memory): chosen when
// setting up, changed in Settings, named by a rule in the root AGENTS.md.

// Languages the welcome and set-up messages are written in.
var languageNames = map[string]string{
	"en":      "English",
	"zh-Hans": "Simplified Chinese (简体中文)",
	"zh-Hant": "Traditional Chinese (繁體中文)",
}

// legacyLanguage: assistants set up before the language was saved were
// written to in Simplified Chinese, and stay so.
const legacyLanguage = "zh-Hans"

func validLanguage(lang string) bool { _, ok := languageNames[lang]; return ok }

// localeLanguage maps a browser or system locale ("zh-TW", "zh_CN.UTF-8",
// "en-US") to a language: Chinese by its script or region, anything else
// English.
func localeLanguage(locale string) string {
	l := strings.ToLower(strings.ReplaceAll(locale, "_", "-"))
	if i := strings.IndexAny(l, ".@"); i >= 0 {
		l = l[:i]
	}
	switch {
	case l != "zh" && !strings.HasPrefix(l, "zh-"):
		return "en"
	case strings.Contains(l, "hant"), strings.HasPrefix(l, "zh-tw"), strings.HasPrefix(l, "zh-hk"), strings.HasPrefix(l, "zh-mo"):
		return "zh-Hant"
	}
	return "zh-Hans"
}

// systemLanguage is the language of this computer's locale, for a set up
// that names none (the page passes the browser's): the first of the
// variables set, as gettext reads them; C and POSIX are English.
func systemLanguage() string {
	if v := os.Getenv("LANGUAGE"); v != "" {
		return localeLanguage(strings.Split(v, ":")[0])
	}
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(k); v != "" {
			return localeLanguage(v)
		}
	}
	return "en"
}

// rulesLanguage is the language the repository's rules name (its root
// AGENTS.md), "" when they name none.
func rulesLanguage(root string) string {
	data, err := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		return ""
	}
	line := languageRule.FindString(lf(string(data)))
	for lang := range languageNames {
		if line != "" && strings.TrimSpace(line) == languageLine(lang) {
			return lang
		}
	}
	return ""
}

// language is the language set up chose; before set up, the computer's.
func (m *Manager) language() string {
	var v assistantsSetting
	m.store.readSetting("assistants", &v)
	if validLanguage(v.Language) {
		return v.Language
	}
	if v.Root != "" {
		return legacyLanguage
	}
	return systemLanguage()
}

// languageLine is the root AGENTS.md rule naming the language.
func languageLine(lang string) string {
	return "- **Language.** Write to the user in " + languageNames[lang] + " unless they write in another language."
}

var languageRule = regexp.MustCompile(`(?m)^- \*\*Language\.\*\* Write to the user in .* unless they write in another language\.[ \t]*\r?$`)

// SetLanguage changes the language and the root rule that names it: the
// line is replaced, or added under the rules' heading when it is missing.
func (m *Manager) SetLanguage(lang string) error {
	if !validLanguage(lang) {
		return errors.New("language: en, zh-Hans or zh-Hant")
	}
	var v assistantsSetting
	m.store.readSetting("assistants", &v)
	v.Language = lang
	if err := m.store.setting("assistants", v); err != nil {
		return err
	}
	// Cards are shown in the language (docs/architecture.md#files-and-settings).
	m.assistantsChanged()
	if v.Root == "" {
		return nil
	}
	p := filepath.Join(v.Root, "AGENTS.md")
	data, err := os.ReadFile(p)
	if err != nil {
		return nil
	}
	text := string(data)
	switch {
	case languageRule.MatchString(text):
		text = languageRule.ReplaceAllLiteralString(text, languageLine(lang))
	case strings.Contains(text, "## Rules for every assistant\n\n"):
		text = strings.Replace(text, "## Rules for every assistant\n\n", "## Rules for every assistant\n\n"+languageLine(lang)+"\n", 1)
	default:
		return nil
	}
	if text == string(data) {
		return nil
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		return err
	}
	m.commitPaths(v.Root, "Write to the user in "+languageNames[lang], []string{"AGENTS.md"})
	return nil
}
