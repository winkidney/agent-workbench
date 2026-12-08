# /// script
# requires-python = ">=3.11"
# dependencies = ["pytest"]
# ///
"""Tests for private_check.py on throwaway repositories in a temp folder."""

import io
import subprocess
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent))
import private_check as pc  # noqa: E402


def run(repo: Path, *args: str) -> str:
    return subprocess.run(["git", "-C", str(repo), *args], check=True, capture_output=True, text=True).stdout


def make_root(tmp: Path) -> Path:
    root = tmp / "assistants"
    (root / "shared" / "machines").mkdir(parents=True)
    (root / "shared" / "private-terms.txt").write_text("# mine\nacme.example  # employer\nzqtool\n甲乙丙\n")
    (root / "shared" / "machines" / "host-zq7.md").write_text("# host-zq7\n")
    run(tmp, "init", "-q", str(root))
    run(root, "config", "user.email", "me@example.org")
    return root


def make_public(tmp: Path) -> Path:
    repo = tmp / "public"
    run(tmp, "init", "-q", "-b", "main", str(repo))
    run(repo, "config", "user.email", "x@example.invalid")
    run(repo, "config", "user.name", "x")
    (repo / "a.md").write_text("generic\n")
    run(repo, "add", "-A")
    run(repo, "commit", "-q", "-m", "init")
    return repo


def test_terms_include_list_computers_home_and_email(tmp_path):
    root = make_root(tmp_path)
    words = pc.terms(root, home="/home/someone")
    assert {"acme.example", "zqtool", "甲乙丙", "host-zq7", "/home/someone/", "me@example.org"} <= set(words)
    assert "mine" not in words and "employer" not in words


def test_whole_words_for_latin_and_any_place_for_cjk(tmp_path):
    pat = pc.pattern(["zqtool", "甲乙丙", "acme.example"])
    assert pat.search("Use ZQTOOL proxy")
    assert not pat.search("azqtoolkit and zqtool_x")
    assert pat.search("频道丁甲乙丙丁")
    assert pat.search("mail at acme.example today")


def test_diff_finds_added_lines_and_messages_only(tmp_path):
    repo = make_public(tmp_path)
    base = run(repo, "rev-parse", "HEAD").strip()
    (repo / "a.md").write_text("generic\nrun it with zqtool\n")
    run(repo, "commit", "-qam", "docs: for acme.example")
    pat = pc.pattern(["zqtool", "acme.example"])
    assert pc.scan_diff(repo, base, "HEAD", pat) == [
        f"commit {run(repo, 'rev-parse', 'HEAD')[:8]} message:0: acme.example",
        "a.md:2: zqtool",
    ]
    (repo / "a.md").write_text("generic\n")
    run(repo, "commit", "-qam", "docs: clean")
    head = run(repo, "rev-parse", "HEAD").strip()
    assert pc.scan_diff(repo, run(repo, "rev-parse", "HEAD~1").strip(), head, pat) == []


def test_hook_scans_what_the_push_sends(tmp_path):
    repo = make_public(tmp_path)
    remote = run(repo, "rev-parse", "HEAD").strip()
    (repo / "b.md").write_text("my host-zq7\n")
    run(repo, "add", "-A")
    run(repo, "commit", "-qm", "add b")
    local = run(repo, "rev-parse", "HEAD").strip()
    pat = pc.pattern(["host-zq7"])
    refs = f"refs/heads/main {local} refs/heads/main {remote}\n"
    assert pc.hook(repo, io.StringIO(refs), pat) == ["b.md:1: host-zq7"]
    # A new branch: every commit no remote has (here: all).
    refs = f"refs/heads/main {local} refs/heads/main {pc.ZERO}\n"
    assert pc.hook(repo, io.StringIO(refs), pat) == ["b.md:1: host-zq7"]
    # Deleting a branch sends nothing.
    assert pc.hook(repo, io.StringIO(f"(delete) {pc.ZERO} refs/heads/x {remote}\n"), pat) == []


def test_install_writes_the_hook_and_keeps_a_foreign_one(tmp_path):
    repo = make_public(tmp_path)
    path = Path(pc.install(repo))
    assert path.name == "pre-push" and "private_check.py" in path.read_text()
    path.write_text("#!/bin/sh\necho mine\n")
    try:
        pc.install(repo)
    except SystemExit:
        pass
    else:
        raise AssertionError("replaced someone else's hook")
