# ADR 0038: The user's private words stay out of public repositories

- Date: 2026-12-09
- Status: accepted; extends 0016 (what `moss export` refuses) and 0031 (what a catalog's definitions may hold)

## Context

Moss's definition, the shared rules and a catalog's assistants are published for everyone, but they are changed from inside one user's repository: Moss improves its own procedure, an assistant gets a fix while the user is using it, and `moss export` or a push carries the result to a public repository. The rule "nothing about the user goes in a definition" was only a sentence. In practice the user's employer, computer name, channel profile, preferred tools and one-off choices ("the user chose this") reached public files, and `moss export` checked only for credentials.

## Decision

1. **The user's list.** `shared/private-terms.txt` in the repository of assistants lists the user's private words, one per line (`#` starts a comment): employer, own projects, channel, personal tools and habits, names. Moss keeps it and adds a word when the user tells it something that must stay out of public repositories. The computers' names (`shared/machines/*.md`), the home folder's path and the repository's git e-mail count without being listed. Words with Latin letters match as whole words without case; other scripts match anywhere.
2. **`moss export` refuses.** A definition file holding one of these words stops the export with the file and the word, like a credential does; nothing more is copied.
3. **A push hook in public clones.** `shared/tools/private_check.py` (shipped with Moss's definition) checks files, a range of commits (added lines and commit messages), and, installed as a git `pre-push` hook (`private_check.py install <clone>`), every commit a push would send that no remote has. Moss adds the hook to each clone of a public repository on each computer (its page in `shared/machines/` lists them). Such a clone's own hook is never replaced.
4. **Where the text goes instead.** A preference or choice of the user's goes in that assistant's `AGENTS.local.md` (or the top one for all); a definition states the default and says how a user changes it. Dated decisions and "the user chose" phrasing do not belong in a definition.

## Consequences

- Leaks are stopped where text leaves the user's computer, whoever wrote it (Moss, another assistant, a work session, the user).
- The list itself is private data and lives only in the private repository; a computer without it checks only computer names, home folder and e-mail.
- A word that is also common (a product name, a tool everyone uses) can block a legitimate change; the hook says to move the text or, if the word is not private, to remove it from the list. `git push --no-verify` bypasses it, which Moss never does.
