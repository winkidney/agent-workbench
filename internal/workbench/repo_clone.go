package workbench

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// The user's own repository of assistants on a new computer. Setting up
// makes a fresh repository with Moss only; the user's assistants are in
// their private repository elsewhere. UseRepository makes that repository
// this computer's in place (Moss runs it when asked, `assistant clone`):
// the folder stays where it is, so sessions working in it carry on, and
// what was here is kept on a local branch. Installed assistants'
// definitions come back from their catalogs at once (ensureShared), not
// only at the next start.

// RepositoryUse is what UseRepository did.
type RepositoryUse struct {
	Root   string `json:"root"`
	Branch string `json:"branch,omitempty"`
	// The local branch that keeps what the repository had before.
	Kept string `json:"kept,omitempty"`
	// The remote was empty: this repository was pushed to it.
	Pushed bool `json:"pushed,omitempty"`
	// The repository already used this remote: nothing was fetched.
	Already    bool     `json:"already,omitempty"`
	Assistants []string `json:"assistants"`
	// Assistants whose definitions could not come back (catalog.go).
	Missing []string `json:"missing,omitempty"`
}

// cloneURL checks a repository's address: one line, not an option.
func cloneURL(url string) (string, error) {
	url = strings.TrimSpace(url)
	if url == "" || strings.HasPrefix(url, "-") || strings.ContainsAny(url, " \t\r\n") {
		return "", errors.New("give the repository's git address, like https://github.com/you/assistants.git")
	}
	return url, nil
}

// UseRepository makes the repository at url this computer's repository of
// assistants. Not set up yet: it is cloned to ~/assistants and set up.
// Set up (a fresh Moss): it becomes the remote, and its default branch
// replaces what is here, which a local branch keeps. An empty remote gets
// this repository instead. A repository that already has another remote is
// left alone.
func (m *Manager) UseRepository(url string) (RepositoryUse, error) {
	url, err := cloneURL(url)
	if err != nil {
		return RepositoryUse{}, err
	}
	root := m.assistantsRoot()
	if root == "" {
		return m.cloneAndSetUp(url)
	}
	if _, err := os.Stat(root); err != nil {
		return RepositoryUse{}, fmt.Errorf("the assistants folder %s is missing: set assistants up again", root)
	}
	out := RepositoryUse{Root: root}
	if have, err := gitRun(root, "remote", "get-url", "origin"); err == nil {
		if strings.TrimSpace(have) != url {
			return out, fmt.Errorf("the assistants repository already uses %s: bring that one's changes in with git pull there", strings.TrimSpace(have))
		}
		out.Already = true
		return m.afterRepository(out), nil
	}
	if _, err := gitRun(root, "remote", "add", "origin", url); err != nil {
		return out, err
	}
	undo := func(err error) (RepositoryUse, error) {
		_, _ = gitRun(root, "remote", "remove", "origin")
		return out, err
	}
	if _, err := gitRun(root, append(slowAbort, "fetch", "-q", "origin")...); err != nil {
		return undo(fmt.Errorf("could not fetch %s (a private repository needs git's sign-in on this computer: gh auth login, then gh auth setup-git): %v", url, err))
	}
	branch, err := remoteBranch(root)
	if err != nil {
		return undo(err)
	}
	if branch == "" {
		// An empty repository: it becomes this one's backup.
		if err := push(root); err != nil {
			return undo(err)
		}
		out.Pushed = true
		return m.afterRepository(out), nil
	}
	kept, err := m.keepLocal(root, url)
	if err != nil {
		return undo(err)
	}
	out.Kept = kept
	m.as.bg.Lock()
	_, err = gitRun(root, "checkout", "-q", "-f", "-B", branch, "origin/"+branch)
	if err == nil {
		_, err = gitRun(root, "branch", "-q", "--set-upstream-to", "origin/"+branch)
	}
	m.as.bg.Unlock()
	if err != nil {
		return undo(err)
	}
	out.Branch = branch
	return m.afterRepository(out), nil
}

// remoteBranch is origin's default branch, "" for an empty repository.
func remoteBranch(root string) (string, error) {
	refs, err := gitRun(root, append(slowAbort, "ls-remote", "--symref", "origin", "HEAD")...)
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(refs, "\n") {
		if rest, ok := strings.CutPrefix(line, "ref: refs/heads/"); ok {
			if name, _, ok := strings.Cut(rest, "\t"); ok {
				return name, nil
			}
		}
	}
	// No HEAD: an empty repository, or one whose HEAD names no branch.
	if heads, _ := gitRun(root, "branch", "-r", "--list", "origin/*"); strings.TrimSpace(heads) != "" {
		return "", errors.New("the repository has branches but no default branch")
	}
	return "", nil
}

// keepLocal commits what the repository has (the secret check applies) and
// keeps it on a local branch, which is never pushed: the automatic push
// sends the current branch only (sync.go).
func (m *Manager) keepLocal(root, url string) (string, error) {
	m.as.bg.Lock()
	defer m.as.bg.Unlock()
	if _, err := gitRun(root, "add", "-A"); err != nil {
		return "", err
	}
	if _, err := gitRun(root, "diff", "--cached", "--quiet"); err != nil {
		if _, err := gitWithName(root, "commit", "-q", "-m", "Assistants on this computer before "+url); err != nil {
			_, _ = gitRun(root, "reset", "-q")
			return "", err
		}
	}
	if _, err := gitRun(root, "rev-parse", "-q", "--verify", "HEAD"); err != nil {
		return "", nil
	}
	kept := "before-clone-" + time.Now().Format("20060102-150405")
	if _, err := gitRun(root, "branch", kept, "HEAD"); err != nil {
		return "", err
	}
	return kept, nil
}

// cloneAndSetUp clones url to ~/assistants and sets it up there, as
// setting up does with a repository cloned by hand.
func (m *Manager) cloneAndSetUp(url string) (RepositoryUse, error) {
	root, err := filepath.Abs(expandHome("~/assistants"))
	if err != nil {
		return RepositoryUse{}, err
	}
	if entries, err := os.ReadDir(root); err == nil && len(entries) > 0 {
		return RepositoryUse{}, fmt.Errorf("%s already has files: set up assistants there first", root)
	}
	if err := os.MkdirAll(filepath.Dir(root), 0o755); err != nil {
		return RepositoryUse{}, err
	}
	if _, err := gitRun(filepath.Dir(root), append(slowAbort, "clone", "-q", "--", url, root)...); err != nil {
		return RepositoryUse{}, fmt.Errorf("could not clone %s (a private repository needs git's sign-in on this computer: gh auth login, then gh auth setup-git): %v", url, err)
	}
	// The agent only names a Moss made anew; the repository brings its own.
	agent := m.defaultAgent()
	if agent == "" {
		agent = "claude"
	}
	if _, err := m.setUp(root, agent, "", ""); err != nil {
		return RepositoryUse{Root: root}, err
	}
	out := RepositoryUse{Root: m.assistantsRoot()}
	out.Branch, _ = remoteBranch(out.Root)
	return m.afterRepository(out), nil
}

// afterRepository brings the repository up to this version (shared files,
// installed assistants' definitions from their catalogs, agent files),
// reads the assistants again and says which are there.
func (m *Manager) afterRepository(out RepositoryUse) RepositoryUse {
	m.ensureShared()
	m.assistantsChanged()
	if m.rt != nil {
		m.rt.poke()
	}
	for _, a := range m.Assistants() {
		out.Assistants = append(out.Assistants, a.Name)
	}
	if lock, err := readLock(out.Root); err == nil {
		for d, e := range lock.Assistants {
			for rel := range e.Files {
				if !safeRel(rel) {
					continue
				}
				if _, err := os.Stat(filepath.Join(out.Root, d, filepath.FromSlash(rel))); err != nil {
					out.Missing = append(out.Missing, d)
					break
				}
			}
		}
		sort.Strings(out.Missing)
	}
	return out
}
