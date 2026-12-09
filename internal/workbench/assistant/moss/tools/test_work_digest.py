# /// script
# requires-python = ">=3.11"
# dependencies = ["pytest"]
# ///
"""Tests for work_digest.py on made-up session records in a temp home."""

import json
import sys
from datetime import datetime, timezone
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent))
import work_digest  # noqa: E402

NOW = datetime(2026, 12, 8, 12, tzinfo=timezone.utc)
TS = "2026-12-07T10:00:00.000Z"


def claude(home: Path, project: str, sid: str, cwd: str, records: list[tuple[str, object]]) -> None:
    d = home / ".claude" / "projects" / project
    d.mkdir(parents=True, exist_ok=True)
    with (d / f"{sid}.jsonl").open("w") as f:
        for kind, content in records:
            f.write(json.dumps({"type": kind, "cwd": cwd, "timestamp": TS,
                                "message": {"content": content}}) + "\n")


def codex(home: Path, name: str, cwd: str, records: list[tuple[str, str]]) -> None:
    d = home / ".codex" / "sessions" / "2026" / "12" / "07"
    d.mkdir(parents=True, exist_ok=True)
    with (d / name).open("w") as f:
        f.write(json.dumps({"type": "session_meta", "payload": {"id": "cx123456", "cwd": cwd}}) + "\n")
        for role, text in records:
            f.write(json.dumps({"type": "response_item", "timestamp": TS, "payload": {
                "type": "message", "role": role,
                "content": [{"type": "input_text" if role == "user" else "output_text", "text": text}]}}) + "\n")


def run(home, root, **kw):
    return work_digest.digest(home=home, root=root, now=NOW, **kw)


def test_keeps_typed_messages_and_last_reply_only(tmp_path):
    root = tmp_path / "assistants"
    root.mkdir()
    claude(tmp_path, "-w", "s1", "/w/proj", [
        ("user", "fix the build"),
        ("assistant", [{"type": "thinking", "thinking": "secret"}, {"type": "tool_use", "name": "Bash"}]),
        ("user", [{"type": "tool_result", "content": "huge output"}]),
        ("assistant", [{"type": "text", "text": "first reply"}]),
        ("user", "<task-notification>done</task-notification>"),
        ("user", "no, use make test instead"),
        ("assistant", [{"type": "text", "text": "done with make test"}]),
    ])
    out = run(tmp_path, root)
    assert "## /w/proj · claude s1 · 2026-12-07 · 2 turns" in out
    assert "- U: fix the build" in out and "- U: no, use make test instead" in out
    assert "A (last): done with make test" in out
    for hidden in ("secret", "huge output", "task-notification", "first reply"):
        assert hidden not in out


def test_skips_assistant_and_scratch_folders(tmp_path):
    root = tmp_path / "assistants"
    (root / "main").mkdir(parents=True)
    claude(tmp_path, "-a", "s1", str(root / "main"), [("user", "remember this")])
    claude(tmp_path, "-t", "s2", "/tmp/x", [("user", "scratch")])
    assert run(tmp_path, root) == ""


def test_codex_records_and_auto_review_skipped(tmp_path):
    root = tmp_path / "assistants"
    root.mkdir()
    codex(tmp_path, "a.jsonl", "/w/game", [
        ("user", "# AGENTS.md instructions for /w/game"),
        ("user", "make the walk cycle smoother"),
        ("assistant", "smoothed"),
    ])
    codex(tmp_path, "b.jsonl", "/w/game", [
        ("user", "The following is the Codex agent history added since your last approval"),
        ("assistant", '{"outcome":"allow"}'),
    ])
    out = run(tmp_path, root)
    assert "codex cx123456" in out and "make the walk cycle smoother" in out
    assert "AGENTS.md instructions" not in out and "approval" not in out


def test_budget_keeps_most_steered_sessions(tmp_path):
    root = tmp_path / "assistants"
    root.mkdir()
    claude(tmp_path, "-w", "busy", "/w/a", [("user", f"step {i}") for i in range(5)])
    claude(tmp_path, "-w", "quiet", "/w/b", [("user", "one thing")])
    out = run(tmp_path, root, max_bytes=work_digest.SESSION_SHARE)
    assert "claude busy" in out and "claude quiet" not in out
    assert "Not shown, 1 shorter sessions: /w/b (1)" in out


def test_old_messages_left_out(tmp_path):
    root = tmp_path / "assistants"
    root.mkdir()
    claude(tmp_path, "-w", "s1", "/w/a", [("user", "hello")])
    assert run(tmp_path, root, days=0) == ""


def test_lists_projects_with_landed_adrs(tmp_path, monkeypatch):
    # The projects are real folders here, in the temporary folder.
    monkeypatch.setattr(work_digest, "work_session", lambda cwd, home, root: bool(cwd))
    root = tmp_path / "assistants"
    root.mkdir()
    proj = tmp_path / "w" / "proj"
    (proj / "docs" / "adr").mkdir(parents=True)
    (proj / "src").mkdir()
    (proj / "docs" / "adr" / "README.md").write_text("# ADRs\n")
    (proj / "docs" / "adr" / "0001-a.md").write_text("# 1. Use the parser\n\n- Status: accepted\n")
    (proj / "docs" / "adr" / "0002-b.md").write_text("# 2. Cache it\n\n## Status\n\nProposed\n")
    (proj / "docs" / "adr" / "0003-c.md").write_text("# 3. Old parser\n\nStatus: superseded\n")
    (proj / "docs" / "adr" / "0004-d.md").write_text("# 4. Tabs\n\n- Status: rejected\n")
    (proj / "docs" / "adr" / "template.md").write_text("# NNNN. Title\n\n## Context\n")
    planned = tmp_path / "w" / "planned"
    (planned / "docs" / "adr").mkdir(parents=True)
    (planned / "docs" / "adr" / "0001-x.md").write_text("- Status: proposed\n")
    claude(tmp_path, "-p", "s1", str(proj / "src"), [("user", "change the parser")])
    claude(tmp_path, "-q", "s2", str(planned), [("user", "plan it")])
    out = run(tmp_path, root)
    assert f"adr {proj} 2" in out
    assert f"adr {planned}" not in out
