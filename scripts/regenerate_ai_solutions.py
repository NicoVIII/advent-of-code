#!/usr/bin/env python3
"""Regenerate AI solutions, each puzzle in a fresh headless Claude Code session.

Usage: regenerate_ai_solutions.py [language/year/day ...]

Without arguments it regenerates every puzzle in PUZZLES, in order; with
arguments only those, e.g. `gleam/2026/01`. For each puzzle it deletes that
day's AI solution and commits the deletion, then asks a new session at the
repository root to solve it. Each session's transcript is kept in LOGS. It
stops at the first session that fails or doesn't land a solution.
"""

import json
import subprocess
import sys
from dataclasses import dataclass
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
LOGS = ROOT / "regenerate-logs"


@dataclass(frozen=True)
class Puzzle:
    language: str
    year: int
    day: int


# A language the maintainer also solves by hand gets a puzzle only after the
# handwritten solution exists, so the two stay independent. Any other language
# gets every puzzle that has a handwritten solution in some language.
PUZZLES = [
    Puzzle("gleam", 2026, 1),
    Puzzle("go", 2026, 1),
    Puzzle("gleam", 2026, 2),
    Puzzle("go", 2026, 2),
]


@dataclass(frozen=True)
class Language:
    name: str
    # One day's solution, relative to the language's project. The first path
    # is the one a solved day always has.
    paths: tuple[str, ...]


LANGUAGES = {
    "gleam": Language(
        "Gleam",
        (
            "src/year{year}/day{day:02}.gleam",
            "src/year{year}/day{day:02}",
            "test/year{year}/day{day:02}_test.gleam",
            "test/year{year}/day{day:02}",
        ),
    ),
    "go": Language("Go", ("year{year}/day{day:02}/main.go", "year{year}/day{day:02}")),
}


class Stop(Exception):
    pass


def parse_puzzle(argument: str) -> Puzzle:
    parts = argument.split("/")
    if len(parts) != 3 or not parts[1].isdigit() or not parts[2].isdigit():
        raise Stop(f"expected language/year/day, e.g. gleam/2026/01, got {argument!r}")
    language, year, day = parts
    if language not in LANGUAGES:
        raise Stop(f"unknown language {language!r}, expected one of {', '.join(LANGUAGES)}")
    return Puzzle(language, int(year), int(day))


def project(puzzle: Puzzle) -> str:
    return f"solutions-ai/{puzzle.language}"


def solution_paths(puzzle: Puzzle) -> list[str]:
    patterns = LANGUAGES[puzzle.language].paths
    return [f"{project(puzzle)}/{pattern.format(year=puzzle.year, day=puzzle.day)}" for pattern in patterns]


def label(puzzle: Puzzle) -> str:
    return f"{puzzle.year} day {puzzle.day:02} in {LANGUAGES[puzzle.language].name}"


def git(*arguments: str) -> str:
    return subprocess.run(["git", "-C", str(ROOT), *arguments], check=True, capture_output=True, text=True).stdout


def ensure_clean(puzzle: Puzzle) -> None:
    if git("status", "--porcelain", "--", project(puzzle)):
        raise Stop(f"{project(puzzle)} has uncommitted changes")


def delete_solution(puzzle: Puzzle) -> None:
    paths = solution_paths(puzzle)
    git("rm", "-r", "--quiet", "--ignore-unmatch", "--", *paths)
    # Committing the deleted files by name leaves other staged work alone.
    deleted = git("diff", "--cached", "--name-only", "--", *paths).splitlines()
    if deleted:
        git("commit", "--quiet", "-m", f"Remove the AI solution of {label(puzzle)} to regenerate it", "--", *deleted)


def run_session(puzzle: Puzzle) -> None:
    LOGS.mkdir(exist_ok=True)
    transcript = LOGS / f"{puzzle.year}-{puzzle.day:02}-{puzzle.language}.jsonl"
    prompt = f"Solve {puzzle.year} day {puzzle.day:02} in {LANGUAGES[puzzle.language].name}."
    with transcript.open("w", encoding="utf-8") as output:
        session = subprocess.run(
            ["claude", "-p", prompt, "--permission-mode", "auto", "--output-format", "stream-json", "--verbose"],
            cwd=ROOT,
            stdout=output,
        )
    lines = transcript.read_text(encoding="utf-8").splitlines()
    result = json.loads(lines[-1]) if lines else {}
    if session.returncode != 0 or result.get("type") != "result" or result.get("is_error"):
        raise Stop(f"the session for {label(puzzle)} failed, see {transcript}")


def ensure_landed(puzzle: Puzzle, branch: str) -> None:
    if git("branch", "--show-current").strip() != branch:
        raise Stop(f"the session for {label(puzzle)} didn't return to {branch}")
    ensure_clean(puzzle)
    if not (ROOT / solution_paths(puzzle)[0]).exists():
        raise Stop(f"the session for {label(puzzle)} landed no solution on {branch}")


def regenerate(puzzle: Puzzle) -> None:
    branch = git("branch", "--show-current").strip()
    ensure_clean(puzzle)
    delete_solution(puzzle)
    print(f"Solving {label(puzzle)}", flush=True)
    run_session(puzzle)
    ensure_landed(puzzle, branch)


def main() -> None:
    try:
        puzzles = [parse_puzzle(argument) for argument in sys.argv[1:]] or PUZZLES
        for puzzle in puzzles:
            regenerate(puzzle)
    except Stop as stop:
        sys.exit(f"Stopped: {stop}")


if __name__ == "__main__":
    main()
