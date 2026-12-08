# /// script
# requires-python = ">=3.11"
# dependencies = []
# ///
"""Stop the user's private words from reaching a public repository.

The words: `shared/private-terms.txt` of the repository of assistants (one
per line, `#` starts a comment; matched without case, as whole words), plus
the names of the computers in `shared/machines/`, the home folder's path and
the git e-mail of the repository of assistants. Moss keeps the list.

  uv run private_check.py scan FILE…            check files (exit 1 on a hit)
  uv run private_check.py diff REPO BASE [HEAD] check lines added since BASE,
                                                and commit messages
  uv run private_check.py hook                  as a git pre-push hook (reads
                                                the refs git passes on stdin)
  uv run private_check.py install REPO          add that hook to REPO

A hit prints the file, line and word, and nothing is pushed.
"""

from __future__ import annotations

import os
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
ZERO = "0" * 40


def git(repo: Path, *args: str) -> str:
    return subprocess.run(["git", "-C", str(repo), *args], capture_output=True, text=True).stdout


def terms(root: Path = ROOT, home: str | None = None) -> list[str]:
    found: list[str] = []
    listed = root / "shared" / "private-terms.txt"
    if listed.is_file():
        for line in listed.read_text(encoding="utf-8").splitlines():
            line = line.split("#", 1)[0].strip()
            if line:
                found.append(line)
    found += [p.stem for p in (root / "shared" / "machines").glob("*.md")]
    home = home if home is not None else os.path.expanduser("~")
    if home and home != "/":
        found.append(home.rstrip("/") + "/")
    email = git(root, "config", "user.email").strip()
    if email:
        found.append(email)
    return sorted(set(found), key=str.lower)


def pattern(words: list[str]) -> re.Pattern | None:
    if not words:
        return None
    parts = []
    for w in words:
        p = re.escape(w)
        # Whole words for Latin letters; CJK has no spaces to bound a word.
        if re.match(r"[A-Za-z0-9_]", w):
            p = r"(?<![A-Za-z0-9_])" + p
        if re.search(r"[A-Za-z0-9_]$", w):
            p = p + r"(?![A-Za-z0-9_])"
        parts.append(p)
    return re.compile("|".join(parts), re.IGNORECASE)


def hits_in(name: str, lines: list[tuple[int, str]], pat: re.Pattern | None) -> list[str]:
    if pat is None:
        return []
    return [f"{name}:{n}: {m.group(0)}" for n, text in lines for m in [pat.search(text)] if m]


def scan_files(paths: list[str], pat) -> list[str]:
    out = []
    for p in paths:
        try:
            text = Path(p).read_text(encoding="utf-8", errors="replace")
        except OSError:
            continue
        out += hits_in(p, list(enumerate(text.splitlines(), 1)), pat)
    return out


def scan_diff(repo: Path, base: str, head: str, pat) -> list[str]:
    """Lines added between base and head, and the messages of its commits."""
    return scan_revs(repo, [head] if base in ("", ZERO) else [f"{base}..{head}"], pat)


def scan_revs(repo: Path, revs: list[str], pat) -> list[str]:
    diff = git(repo, "log", "-p", "--format=COMMIT %H%n%B%nENDMSG", "--no-color", "--unified=0", *revs)
    out, name, line, in_msg, commit = [], "", 0, False, ""
    for raw in diff.splitlines():
        if raw.startswith("COMMIT "):
            commit, in_msg = raw[7:15], True
            continue
        if in_msg:
            if raw == "ENDMSG":
                in_msg = False
            else:
                out += hits_in(f"commit {commit} message", [(0, raw)], pat)
            continue
        if raw.startswith("+++ "):
            name = raw[6:] if raw.startswith("+++ b/") else raw[4:]
        elif raw.startswith("@@"):
            m = re.search(r"\+(\d+)", raw)
            line = int(m.group(1)) if m else 0
        elif raw.startswith("+") and not raw.startswith("+++"):
            out += hits_in(name, [(line, raw[1:])], pat)
            line += 1
    return out


def hook(repo: Path, stdin, pat) -> list[str]:
    """git pre-push: every commit the push sends that no remote has."""
    out = []
    for ref in stdin.read().splitlines():
        parts = ref.split()
        if len(parts) != 4 or parts[1] == ZERO:
            continue  # a deleted ref
        local, remote = parts[1], parts[3]
        if remote != ZERO and git(repo, "cat-file", "-t", remote).strip():
            out += scan_revs(repo, [f"{remote}..{local}"], pat)
        else:
            out += scan_revs(repo, [local, "--not", "--remotes"], pat)
    return out


HOOK = """#!/bin/sh
# Added by private_check.py: stops the user's private words from being pushed.
exec uv run --quiet {script} hook
"""


def install(repo: Path) -> str:
    hooks = Path(git(repo, "rev-parse", "--git-path", "hooks").strip() or ".git/hooks")
    if not hooks.is_absolute():
        hooks = repo / hooks
    hooks.mkdir(parents=True, exist_ok=True)
    path = hooks / "pre-push"
    if path.exists() and "private_check.py" not in path.read_text(errors="replace"):
        raise SystemExit(f"{path} exists and is not ours; add `uv run {Path(__file__).resolve()} hook` to it")
    path.write_text(HOOK.format(script=Path(__file__).resolve()))
    path.chmod(0o755)
    return str(path)


def main(argv: list[str]) -> int:
    if not argv:
        print(__doc__)
        return 2
    pat = pattern(terms())
    cmd, rest = argv[0], argv[1:]
    if cmd == "install" and rest:
        print(install(Path(rest[0]).resolve()))
        return 0
    if cmd == "scan":
        found = scan_files(rest, pat)
    elif cmd == "diff" and len(rest) >= 2:
        found = scan_diff(Path(rest[0]), rest[1], rest[2] if len(rest) > 2 else "HEAD", pat)
    elif cmd == "hook":
        found = hook(Path.cwd(), sys.stdin, pat)
    else:
        print(__doc__)
        return 2
    for f in found:
        print(f"private word: {f}", file=sys.stderr)
    if found:
        print("Not pushed: move these to the user's own files (AGENTS.local.md, shared/), "
              "or remove the word from shared/private-terms.txt if it is not private.", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
