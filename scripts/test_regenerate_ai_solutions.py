"""Drives the script against throwaway repositories, with a stand-in for claude."""

import os
import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

SCRIPT = Path(__file__).with_name("regenerate_ai_solutions.py")

# Solves the puzzle its prompt names by committing the day's entry file, or
# with FAKE_CLAUDE=idle answers without writing anything.
FAKE_CLAUDE = """#!/usr/bin/env python3
import json, os, re, subprocess, sys
from pathlib import Path

prompt = sys.argv[sys.argv.index("-p") + 1]
year, day, language = re.fullmatch(r"Solve (\\d+) day (\\d+) in (\\w+)\\.", prompt).groups()
if os.environ.get("FAKE_CLAUDE") != "idle":
    entry = {
        "Gleam": f"solutions-ai/gleam/src/year{year}/day{day}.gleam",
        "Go": f"solutions-ai/go/year{year}/day{day}/main.go",
    }[language]
    Path(entry).parent.mkdir(parents=True, exist_ok=True)
    Path(entry).write_text("new\\n")
    subprocess.run(["git", "add", entry], check=True)
    subprocess.run(["git", "commit", "--quiet", "-m", f"Solve {year} day {day} in {language}"], check=True)
print(json.dumps({"type": "result", "is_error": False}))
"""


class RegenerateAiSolutions(unittest.TestCase):
    def setUp(self) -> None:
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.root = Path(folder.name) / "repository"
        (self.root / "scripts").mkdir(parents=True)
        shutil.copy(SCRIPT, self.root / "scripts")
        self.git("init", "--quiet", "--initial-branch=main")
        self.git("config", "user.name", "Test")
        self.git("config", "user.email", "test@example.com")
        self.bin = Path(folder.name) / "bin"
        self.bin.mkdir()
        claude = self.bin / "claude"
        claude.write_text(FAKE_CLAUDE, encoding="utf-8")
        claude.chmod(0o755)

    def git(self, *arguments: str) -> str:
        result = subprocess.run(["git", "-C", str(self.root), *arguments], check=True, capture_output=True, text=True)
        return result.stdout

    def commit(self, *paths: str) -> None:
        for path in paths:
            file = self.root / path
            file.parent.mkdir(parents=True, exist_ok=True)
            file.write_text("old\n", encoding="utf-8")
        self.git("add", "--all")
        self.git("commit", "--quiet", "-m", "Old solutions")

    def regenerate(self, *puzzles: str, claude: str = "solve") -> subprocess.CompletedProcess[str]:
        environment = {**os.environ, "PATH": f"{self.bin}{os.pathsep}{os.environ['PATH']}", "FAKE_CLAUDE": claude}
        return subprocess.run(
            [sys.executable, str(self.root / "scripts" / SCRIPT.name), *puzzles],
            env=environment,
            capture_output=True,
            text=True,
        )

    def test_replaces_each_solution_with_a_new_one(self) -> None:
        # Arrange
        self.commit(
            "solutions-ai/gleam/src/year2026/day01.gleam",
            "solutions-ai/gleam/src/year2026/day01/parser.gleam",
            "solutions-ai/gleam/test/year2026/day01_test.gleam",
            "solutions-ai/go/year2026/day01/main.go",
            "solutions-ai/go/year2026/day01/parser/parser.go",
        )
        # Act
        result = self.regenerate("gleam/2026/01", "go/2026/01")
        # Assert
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(
            self.git("ls-files", "solutions-ai").split(),
            ["solutions-ai/gleam/src/year2026/day01.gleam", "solutions-ai/go/year2026/day01/main.go"],
        )
        self.assertEqual((self.root / "solutions-ai/gleam/src/year2026/day01.gleam").read_text(), "new\n")
        self.assertEqual(
            self.git("log", "--format=%s", "-4").splitlines(),
            [
                "Solve 2026 day 01 in Go",
                "Remove the AI solution of 2026 day 01 in Go to regenerate it",
                "Solve 2026 day 01 in Gleam",
                "Remove the AI solution of 2026 day 01 in Gleam to regenerate it",
            ],
        )
        self.assertTrue((self.root / "regenerate-logs/2026-01-gleam.jsonl").exists())

    def test_leaves_other_days_and_handwritten_solutions_alone(self) -> None:
        # Arrange
        self.commit(
            "solutions-ai/gleam/src/year2026/day01.gleam",
            "solutions-ai/gleam/src/year2026/day10.gleam",
            "solutions/gleam/src/year2026/day01.gleam",
        )
        # Act
        result = self.regenerate("gleam/2026/01")
        # Assert
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual((self.root / "solutions-ai/gleam/src/year2026/day10.gleam").read_text(), "old\n")
        self.assertEqual((self.root / "solutions/gleam/src/year2026/day01.gleam").read_text(), "old\n")

    def test_stops_when_a_session_lands_no_solution(self) -> None:
        # Arrange
        self.commit("solutions-ai/gleam/src/year2026/day01.gleam", "solutions-ai/go/year2026/day01/main.go")
        # Act
        result = self.regenerate("gleam/2026/01", "go/2026/01", claude="idle")
        # Assert
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("landed no solution", result.stderr)
        self.assertEqual((self.root / "solutions-ai/go/year2026/day01/main.go").read_text(), "old\n")

    def test_refuses_to_delete_uncommitted_work(self) -> None:
        # Arrange
        self.commit("solutions-ai/gleam/src/year2026/day01.gleam")
        (self.root / "solutions-ai/gleam/src/year2026/day01.gleam").write_text("edited\n", encoding="utf-8")
        # Act
        result = self.regenerate("gleam/2026/01")
        # Assert
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("uncommitted changes", result.stderr)
        self.assertEqual((self.root / "solutions-ai/gleam/src/year2026/day01.gleam").read_text(), "edited\n")


if __name__ == "__main__":
    unittest.main()
