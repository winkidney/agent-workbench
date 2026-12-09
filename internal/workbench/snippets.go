package workbench

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
)

// Snippets (docs/architecture.md#snippets): short prompts the user keeps in one Markdown file of
// the wiki, inserted in the composer with "/s" and edited with "/snippets".
// The page parses the file; the server only reads and writes it. The file
// lies outside any session's directory (a Moss session runs in main/), so it
// has its own endpoint rather than the preview panel's text API, and only
// this one path of the repository of assistants is reachable through it.

const snippetsFile = "shared/wiki/snippets.md"

// snippetsTemplate is what a missing file opens as; saving it creates it.
const snippetsTemplate = `# Snippets

Type ` + "`/s `" + ` in the composer to insert one; ` + "`/snippets`" + ` edits this file.
Each snippet is a "## name" section; an optional "> " line under it describes it,
and the rest of the section is the text inserted.

## example
> What a snippet looks like
Review the current changes for bugs, most severe first.
`

var (
	errNoAssistants    = errors.New("assistants are not set up")
	errSnippetsChanged = errors.New("the snippets file changed")
	errSnippetsOutside = errors.New("the snippets file is outside the repository of assistants")
)

// snippetsPath is the snippets file, links followed, once it is known to be
// inside the repository of assistants. A missing file is named as it would
// be created (its folder resolved), with exists false.
func (m *Manager) snippetsPath() (full string, exists bool, err error) {
	root := m.assistantsRoot()
	if root == "" {
		return "", false, errNoAssistants
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return "", false, err
	}
	inside := func(p string) bool {
		rel, err := filepath.Rel(root, p)
		return err == nil && rel != "." && filepath.IsLocal(rel)
	}
	full = filepath.Join(root, filepath.FromSlash(snippetsFile))
	if real, err := filepath.EvalSymlinks(full); err == nil {
		if !inside(real) {
			return "", false, errSnippetsOutside
		}
		return real, true, nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", false, err
	}
	// It would be created, with any folders missing on the way: the nearest
	// folder there (shared/wiki, shared or the root), links followed, must be
	// in the repository, and no link that leads nowhere is created through.
	if _, err := os.Lstat(full); err == nil {
		return "", false, errSnippetsOutside
	}
	missing := []string{filepath.Base(full)}
	dir := filepath.Dir(full)
	for {
		real, err := filepath.EvalSymlinks(dir)
		if err == nil {
			if real != root && !inside(real) {
				return "", false, errSnippetsOutside
			}
			dir = real
			break
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return "", false, err
		}
		if _, err := os.Lstat(dir); err == nil {
			return "", false, errSnippetsOutside
		}
		if dir == root || filepath.Dir(dir) == dir {
			return "", false, err
		}
		missing = append([]string{filepath.Base(dir)}, missing...)
		dir = filepath.Dir(dir)
	}
	return filepath.Join(append([]string{dir}, missing...)...), false, nil
}

// ReadSnippets is the snippets file's text and stamp; the template, with no
// stamp, while there is none.
func (m *Manager) ReadSnippets() (text, stamp string, exists bool, err error) {
	full, exists, err := m.snippetsPath()
	if err != nil || !exists {
		return snippetsTemplate, "", false, err
	}
	f, err := os.Open(full)
	if err != nil {
		return "", "", true, err
	}
	defer f.Close()
	// The stamp is taken first: a change while reading shows as one on save.
	info, err := f.Stat()
	if err != nil {
		return "", "", true, err
	}
	if !info.Mode().IsRegular() {
		return "", "", true, errors.New("the snippets file is not a file")
	}
	data, err := io.ReadAll(io.LimitReader(f, textEditMax+1))
	if err != nil {
		return "", "", true, err
	}
	if len(data) > textEditMax {
		return "", "", true, errTooLarge
	}
	if !looksText(data, true) {
		return "", "", true, errNotText
	}
	return string(data), fileStamp(info), true, nil
}

var (
	errTooLarge = errors.New("over 1 MB")
	errNotText  = errors.New("not UTF-8 text")
)

// WriteSnippets saves text as the whole snippets file, if it is still the
// version it was read as. Stamp "new" creates it, and only if nobody did
// since; any other stamp must match the file's. The file is written in place,
// as the preview panel's editor does.
func (m *Manager) WriteSnippets(text, stamp string) (string, error) {
	if len(text) > textEditMax {
		return "", errTooLarge
	}
	if !looksText([]byte(text), true) {
		return "", errNotText
	}
	full, exists, err := m.snippetsPath()
	if err != nil {
		return "", err
	}
	var f *os.File
	if stamp == "new" {
		if exists {
			return "", errSnippetsChanged
		}
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return "", err
		}
		f, err = os.OpenFile(full, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, fs.ErrExist) {
			return "", errSnippetsChanged
		}
	} else {
		if !exists {
			return "", errSnippetsChanged
		}
		info, serr := os.Stat(full)
		if serr != nil || !info.Mode().IsRegular() || stamp != fileStamp(info) {
			return "", errSnippetsChanged
		}
		f, err = os.OpenFile(full, os.O_WRONLY|os.O_TRUNC, 0)
	}
	if err != nil {
		return "", err
	}
	_, err = f.WriteString(text)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return "", err
	}
	info, err := os.Stat(full)
	if err != nil {
		return "", err
	}
	return fileStamp(info), nil
}

// snippetsAPI: GET /api/snippets reads the file, PUT /api/snippets?stamp=…
// saves the request's text over it.
func (s *Server) snippetsAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method == http.MethodPut {
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, textEditMax))
		if err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				http.Error(w, "Too large to save here (over 1 MB).", http.StatusRequestEntityTooLarge)
				return
			}
			bad(w, err)
			return
		}
		stamp, err := s.Manager.WriteSnippets(string(data), r.URL.Query().Get("stamp"))
		if errors.Is(err, errSnippetsChanged) {
			_, now, _, _ := s.Manager.ReadSnippets()
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusConflict)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "changed", "stamp": now})
			return
		}
		if err != nil {
			snippetsError(w, err)
			return
		}
		writeJSON(w, map[string]string{"stamp": stamp})
		return
	}
	text, stamp, exists, err := s.Manager.ReadSnippets()
	if err != nil {
		snippetsError(w, err)
		return
	}
	writeJSON(w, map[string]any{"text": text, "stamp": stamp, "exists": exists, "path": snippetsFile})
}

func snippetsError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errNoAssistants):
		http.Error(w, "Set up assistants first: snippets are kept in their wiki.", http.StatusNotFound)
	case errors.Is(err, errTooLarge):
		http.Error(w, "The snippets file is too large (over 1 MB).", http.StatusRequestEntityTooLarge)
	case errors.Is(err, errNotText):
		http.Error(w, "The snippets file is not UTF-8 text.", http.StatusUnsupportedMediaType)
	case errors.Is(err, fs.ErrPermission):
		http.Error(w, "The snippets file is read-only.", http.StatusForbidden)
	case errors.Is(err, errSnippetsOutside):
		http.Error(w, err.Error(), http.StatusForbidden)
	default:
		http.Error(w, "Snippets: "+err.Error(), http.StatusInternalServerError)
	}
}
