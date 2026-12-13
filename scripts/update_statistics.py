#!/usr/bin/env python3
"""Write docs/statistics.md from the solutions tracked in a repository.

Usage: update_statistics.py [repository root]

Expects <root folder>/<language>/.../<year>/.../<day>, where a year is "2024" or
"year2024" and a day is "02" or "day02", as a folder or as a file name.
"""

import re
import subprocess
import sys
from collections import defaultdict
from dataclasses import dataclass
from pathlib import Path, PurePosixPath

PAGE = "docs/statistics.md"
SECTIONS = {"Handwritten": "solutions", "AI": "solutions-ai"}
LANGUAGE_NAMES = {"fsharp": "F#", "csharp": "C#"}

YEAR = re.compile(r"(?:year)?(20\d\d)", re.IGNORECASE)
DAY = re.compile(r"(?:day)?(0?[1-9]|1\d|2[0-5])", re.IGNORECASE)
TEST_FOLDERS = {"test", "tests"}
SYMLINK_MODE = "120000"
NOT_CODE = {
    "", ".csproj", ".fsproj", ".json", ".lock", ".md", ".png", ".sln", ".slnx",
    ".svg", ".toml", ".txt", ".xml", ".yaml", ".yml",
}  # fmt: skip


@dataclass(frozen=True)
class CodeFile:
    language: str
    year: int
    day: int | None
    is_test: bool
    lines: int


def tracked_files(root: Path, folder: str) -> list[PurePosixPath]:
    """List tracked files without symlinks, which lead to the puzzle data."""
    output = subprocess.run(
        ["git", "-C", str(root), "ls-files", "--stage", "-z", "--", f"{folder}/"],
        check=True,
        capture_output=True,
        encoding="utf-8",
    ).stdout
    entries = (entry.split("\t", 1) for entry in output.split("\0") if entry)
    return [PurePosixPath(path) for meta, path in entries if not meta.startswith(SYMLINK_MODE)]


def first_number(pattern: re.Pattern[str], names: list[str]) -> tuple[int, int] | None:
    """Return the position and number of the first name the pattern matches."""
    for index, name in enumerate(names):
        if match := pattern.fullmatch(name):
            return index, int(match[1])
    return None


def count_lines(path: Path) -> int:
    return sum(1 for line in path.read_bytes().splitlines() if line.strip())


def read_code_file(root: Path, path: PurePosixPath) -> CodeFile | None:
    """Return None for files that aren't code or belong to no year."""
    if path.suffix.lower() in NOT_CODE or len(path.parts) < 3:
        return None
    names = [*path.parts[2:-1], path.stem]
    year = first_number(YEAR, names)
    if year is None:
        return None
    day = first_number(DAY, names[year[0] + 1 :])
    return CodeFile(
        language=path.parts[1],
        year=year[1],
        day=day[1] if day else None,
        is_test=not TEST_FOLDERS.isdisjoint(names),
        lines=count_lines(root / path),
    )


def language_name(folder: str) -> str:
    return LANGUAGE_NAMES.get(folder, folder.capitalize())


def warn_about_unknown_layouts(folder: str, paths: list[PurePosixPath], files: list[CodeFile]) -> None:
    languages = {path.parts[1] for path in paths if len(path.parts) > 2}
    with_days = {file.language for file in files if file.day}
    for language in sorted(languages - with_days):
        print(f"::warning::No days found in {folder}/{language}", file=sys.stderr)


def table(rows: dict[str, dict[int, int]], years: list[int]) -> str:
    lines = [
        "| | " + " | ".join(map(str, years)) + " |",
        "|---|" + "---:|" * len(years),
    ]
    for name, values in rows.items():
        cells = (str(values.get(year, "")) for year in years)
        lines.append(f"| {name} | " + " | ".join(cells) + " |")
    return "\n".join(lines)


def days_table(files: list[CodeFile], years: list[int]) -> str:
    days: dict[str, dict[int, set[int]]] = defaultdict(lambda: defaultdict(set))
    any_language: dict[int, set[int]] = defaultdict(set)
    for file in files:
        if file.day and not file.is_test:
            days[language_name(file.language)][file.year].add(file.day)
            any_language[file.year].add(file.day)
    rows = {**dict(sorted(days.items())), "**Any language**": any_language}
    counts = {name: {year: len(found) for year, found in row.items()} for name, row in rows.items()}
    return table(counts, years)


def lines_by_language(files: list[CodeFile]) -> dict[str, dict[int, int]]:
    lines: dict[str, dict[int, int]] = defaultdict(lambda: defaultdict(int))
    for file in files:
        lines[language_name(file.language)][file.year] += file.lines
    return dict(sorted(lines.items()))


def treemap(lines: dict[str, dict[int, int]]) -> str:
    output = ["```mermaid", "treemap-beta"]
    for language, by_year in lines.items():
        output.append(f'"{language}"')
        output += [f'    "{year}": {count}' for year, count in sorted(by_year.items()) if count]
    return "\n".join([*output, "```"])


def section(title: str, files: list[CodeFile]) -> str:
    if not files:
        return f"## {title}\n\nNothing here yet."
    years = sorted({file.year for file in files})
    lines = lines_by_language(files)
    return f"""## {title}

### Days with a solution

{days_table(files, years)}

### Lines of code

{treemap(lines)}

<details>
<summary>As a table</summary>

{table(lines, years)}

</details>"""


def page(root: Path) -> str:
    sections = []
    for title, folder in SECTIONS.items():
        paths = tracked_files(root, folder)
        files = [file for path in paths if (file := read_code_file(root, path))]
        warn_about_unknown_layouts(folder, paths, files)
        sections.append(section(title, files))
    intro = """<!-- Generated by scripts/update_statistics.py, changes here get overwritten. -->

# Statistics

A day counts as soon as there is code for it, even if only one part is solved. Lines of code cover everything in the year folders, including tests and comments, but no empty lines. Each treemap has its own scale."""
    return "\n\n".join([intro, *sections]) + "\n"


def main() -> None:
    root = Path(sys.argv[1]) if len(sys.argv) > 1 else Path(__file__).resolve().parent.parent
    target = root / PAGE
    target.parent.mkdir(exist_ok=True)
    target.write_text(page(root), encoding="utf-8")


if __name__ == "__main__":
    main()
