# /// script
# requires-python = ">=3.11"
# dependencies = ["pytest"]
# ///
"""Tests for memory_report.py on throwaway repositories in a temp folder."""

import subprocess
import sys
from datetime import date
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent))
import memory_report  # noqa: E402

TODAY = date(2026, 12, 8)


def run(root: Path, *args: str) -> None:
    subprocess.run(["git", "-C", str(root), *args], check=True, capture_output=True)


def make_repo(path: Path) -> Path:
    path.mkdir()
    run(path, "init", "-q", "-b", "master")
    run(path, "config", "user.email", "test@example.invalid")
    run(path, "config", "user.name", "test")
    for name in ("main", "mail"):
        (path / name / "state").mkdir(parents=True)
        (path / name / "assistant.toml").write_text(f'name = "{name}"\n')
        (path / name / "state" / "handoff.md").write_text("# Handoff\n")
        (path / name / "state" / "loops.md").write_text("# Open items\n")
    (path / "shared" / "wiki").mkdir(parents=True)
    (path / "shared" / "wiki" / "index.md").write_text("# Index\n\n- [a.md](a.md) — a\n")
    (path / "shared" / "wiki" / "a.md").write_text("# A\n")
    run(path, "add", "-A")
    run(path, "commit", "-q", "-m", "init")
    return path


def issues(lines):
    return [l for l in lines if not l.startswith(("review ", "read-every-session "))]


def test_tidy_repo_reports_only_review_and_total(tmp_path):
    repo = make_repo(tmp_path / "repo")
    lines = memory_report.report(repo, TODAY, home=tmp_path)
    assert issues(lines) == []
    assert lines[-1].startswith("read-every-session ")
    assert "review shared/wiki/a.md" in lines[0]


def test_budgets(tmp_path):
    repo = make_repo(tmp_path / "repo")
    (repo / "main" / "state" / "handoff.md").write_text("x" * 3000)
    (repo / "mail" / "state" / "inbox.md").write_text("x" * 9000)
    (repo / "mail" / "state" / "small.md").write_text("x" * 3000)
    (repo / "shared" / "wiki" / "big.md").write_text("x" * 9000)
    (repo / "shared" / "wiki" / "snippets.md").write_text("x" * 9000)
    assert issues(memory_report.report(repo, TODAY, home=tmp_path)) == [
        "over mail/state/inbox.md 9000 (budget 8192)",
        "over main/state/handoff.md 3000 (budget 2048)",
        "over shared/wiki/big.md 9000 (budget 8192)",
    ]


def test_overdue_proposals_and_dated_index(tmp_path):
    repo = make_repo(tmp_path / "repo")
    (repo / "mail" / "state" / "loops.md").write_text(
        "- [ ] 2026-12-01 late\n- [ ] 2026-12-08 today\n- [x] 2026-11-01 done\n- [ ] no date\n"
    )
    (repo / "mail" / "state" / "proposals.md").write_text(
        "# Proposals\n\n- [ ] 2026-12-07 sort bulk mail by day (scope: local; evidence: x)\n"
    )
    (repo / "shared" / "wiki" / "index.md").write_text(
        "# Index\n\n- [a.md](a.md) — a, used 2026-12-02\n"
    )
    assert issues(memory_report.report(repo, TODAY, home=tmp_path)) == [
        "overdue mail 1",
        "proposals mail 1",
        "index-dated 1",
    ]


def test_review_lists_pages_unchanged_longest(tmp_path):
    repo = make_repo(tmp_path / "repo")
    for name in ("b", "c", "d"):
        (repo / "shared" / "wiki" / f"{name}.md").write_text(name)
    run(repo, "add", "-A")
    run(repo, "commit", "-q", "-m", "more", "--date", "2026-12-01T00:00:00")
    reviews = [l.split()[1] for l in memory_report.report(repo, TODAY, home=tmp_path) if l.startswith("review ")]
    assert len(reviews) == 3
    assert "shared/wiki/index.md" not in reviews


def test_reads_nothing_outside_state_and_wiki(tmp_path):
    repo = make_repo(tmp_path / "repo")
    (repo / "main" / "log.md").write_text("x" * 50000)
    (repo / "main" / "raw").mkdir()
    (repo / "main" / "raw" / "big.md").write_text("x" * 50000)
    assert issues(memory_report.report(repo, TODAY, home=tmp_path)) == []


def test_work_memory_over_budget(tmp_path):
    repo = make_repo(tmp_path / "repo")
    mem = tmp_path / ".claude" / "projects" / "-work-a" / "memory"
    mem.mkdir(parents=True)
    (mem / "MEMORY.md").write_text("- x\n")
    (mem / "big.md").write_text("x" * 9000)
    small = tmp_path / ".claude" / "projects" / "-work-b" / "memory"
    small.mkdir(parents=True)
    (small / "a.md").write_text("x" * 100)
    assert issues(memory_report.report(repo, TODAY, home=tmp_path)) == [
        f"work-memory {mem} 2 9004",
    ]
