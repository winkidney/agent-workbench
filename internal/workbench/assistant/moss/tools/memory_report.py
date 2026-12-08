# /// script
# requires-python = ">=3.11"
# dependencies = []
# ///
"""Report what in the assistants' memory needs tidying this week.

Run by Moss's "Weekly tidy" (AGENTS.md). Reads only; changes nothing. Moss
tidies its own files and asks each assistant named here to tidy its own.

Output, one line each:
  over <path> <bytes> (budget <bytes>)   a file read often, over its budget
  overdue <folder> <n>                   open items in state/loops.md past their date
  proposals <folder> <n>                 rule proposals waiting for the user
  index-dated <n>                        lines in the wiki index carrying a date
  review <page> <YYYY-MM-DD>             wiki pages unchanged the longest (rotating review)
  work-memory <dir> <files> <bytes>      a CLI memory folder on this computer that grew
                                         (a file over 8 KB, or 16 KB in all): propose a cleanup
  read-every-session <bytes>             handoff + loops of every assistant, and the wiki index
"""

from __future__ import annotations

import re
import subprocess
import sys
from datetime import date
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]

HANDOFF_BUDGET = 2048
FILE_BUDGET = 8192
REVIEW_PAGES = 3
# The user's own lists: they grow on purpose and are read only when needed.
USER_LISTS = {"snippets.md", "bookmarks.md"}

OPEN_ITEM = re.compile(r"^\s*- \[ \] (\d{4}-\d{2}-\d{2})?")
DATE = re.compile(r"\b\d{4}-\d{2}-\d{2}\b")


def assistants(root: Path) -> list[Path]:
    return sorted(p.parent for p in root.glob("*/assistant.toml"))


def open_items(path: Path) -> list[str | None]:
    """The date of each open item (`- [ ] YYYY-MM-DD …`), None when it has none."""
    if not path.is_file():
        return []
    found = []
    for line in path.read_text(encoding="utf-8", errors="replace").splitlines():
        m = OPEN_ITEM.match(line)
        if m:
            found.append(m.group(1))
    return found


def last_changed(root: Path, page: Path) -> str:
    out = subprocess.run(
        ["git", "-C", str(root), "log", "-1", "--format=%cs", "--", str(page.relative_to(root))],
        capture_output=True,
        text=True,
    ).stdout.strip()
    return out or "0000-00-00"


def work_memory(home: Path) -> list[str]:
    """Claude Code's per-project memory on this computer (not in any repository)."""
    lines = []
    for mem in sorted((home / ".claude" / "projects").glob("*/memory")):
        files = [f for f in mem.glob("*.md") if f.is_file()]
        sizes = [f.stat().st_size for f in files]
        if sizes and (max(sizes) > FILE_BUDGET or sum(sizes) > 2 * FILE_BUDGET):
            lines.append(f"work-memory {mem} {len(files)} {sum(sizes)}")
    return lines


def report(root: Path = ROOT, today: date | None = None, home: Path | None = None) -> list[str]:
    today_s = (today or date.today()).isoformat()
    lines: list[str] = []
    read_every_session = 0

    for folder in assistants(root):
        state = folder / "state"
        name = folder.name
        for f in sorted(state.glob("*")) if state.is_dir() else []:
            if not f.is_file() or f.name.startswith("."):
                continue
            size = f.stat().st_size
            budget = HANDOFF_BUDGET if f.name == "handoff.md" else FILE_BUDGET
            if f.name in ("handoff.md", "loops.md"):
                read_every_session += size
            if size > budget:
                lines.append(f"over {f.relative_to(root)} {size} (budget {budget})")
        overdue = [d for d in open_items(state / "loops.md") if d and d < today_s]
        if overdue:
            lines.append(f"overdue {name} {len(overdue)}")
        proposals = open_items(state / "proposals.md")
        if proposals:
            lines.append(f"proposals {name} {len(proposals)}")

    wiki = root / "shared" / "wiki"
    if wiki.is_dir():
        index = wiki / "index.md"
        if index.is_file():
            read_every_session += index.stat().st_size
            dated = [
                l for l in index.read_text(encoding="utf-8", errors="replace").splitlines()
                if l.lstrip().startswith("- ") and DATE.search(l)
            ]
            if dated:
                lines.append(f"index-dated {len(dated)}")
        pages = sorted(
            p for p in wiki.rglob("*.md") if p.name != "index.md" and p.name not in USER_LISTS
        )
        for p in pages:
            size = p.stat().st_size
            if size > FILE_BUDGET:
                lines.append(f"over {p.relative_to(root)} {size} (budget {FILE_BUDGET})")
        changed = {p: last_changed(root, p) for p in pages}
        for p in sorted(pages, key=lambda p: (changed[p], str(p)))[:REVIEW_PAGES]:
            lines.append(f"review {p.relative_to(root)} {changed[p]}")

    lines += work_memory(home or Path.home())
    lines.append(f"read-every-session {read_every_session}")
    return lines


def main() -> int:
    for line in report():
        print(line)
    return 0


if __name__ == "__main__":
    sys.exit(main())
