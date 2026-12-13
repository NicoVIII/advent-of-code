"""Drives the script against throwaway repositories."""

import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

SCRIPT = Path(__file__).with_name("update_statistics.py")


class UpdateStatistics(unittest.TestCase):
    def setUp(self) -> None:
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.root = Path(folder.name)
        self.git("init", "--quiet")

    def git(self, *arguments: str) -> None:
        subprocess.run(["git", "-C", str(self.root), *arguments], check=True)

    def add(self, path: str, content: str = "code\n") -> None:
        file = self.root / path
        file.parent.mkdir(parents=True, exist_ok=True)
        file.write_text(content, encoding="utf-8")

    def generate(self) -> tuple[str, str]:
        self.git("add", "--all")
        result = subprocess.run(
            [sys.executable, str(SCRIPT), str(self.root)], check=True, capture_output=True, encoding="utf-8"
        )
        return (self.root / "docs/statistics.md").read_text(encoding="utf-8"), result.stderr

    def test_counts_a_day_once_for_every_way_to_name_it(self) -> None:
        # Arrange
        self.add("solutions/fsharp/2022/01/Program.fs")
        self.add("solutions/fsharp/2022/01/Helper.fs")
        self.add("solutions/gleam/src/year2022/day01.gleam")
        self.add("solutions/gleam/src/year2022/day01/parser.gleam")
        self.add("solutions/gleam/src/year2022/day02.gleam")
        self.add("solutions/gleam/2023/day25/src/day25.gleam")
        # Act
        page, warnings = self.generate()
        # Assert
        self.assertIn("| | 2022 | 2023 |\n", page)
        self.assertIn("| F# | 1 |  |\n", page)
        self.assertIn("| Gleam | 2 | 1 |\n", page)
        self.assertIn("| **Any language** | 2 | 1 |\n", page)
        self.assertEqual(warnings, "")

    def test_ignores_days_without_solution_code(self) -> None:
        # Arrange
        self.add("solutions/go/2022/01/main.go")
        self.add("solutions/go/2022/02/README.md")
        self.add("solutions/go/test/2022/day03/some_test.go")
        (self.root / "solutions/go/2022/04").symlink_to("../../../puzzle-data/2022")
        # Act
        page, _ = self.generate()
        # Assert
        self.assertIn("| Go | 1 |\n| **Any language** | 1 |\n", page)

    def test_sums_non_empty_lines_per_language_and_year(self) -> None:
        # Arrange
        self.add("solutions/go/2022/01/main.go", "a\n\n  \nb\n")
        self.add("solutions/go/2022/shared/grid.go", "a\nb\nc")
        self.add("solutions/go/2023/01/main.go", "a\n")
        # Act
        page, _ = self.generate()
        # Assert
        self.assertIn('```mermaid\ntreemap-beta\n"Go"\n    "2022": 5\n    "2023": 1\n```', page)
        self.assertIn("| Go | 5 | 1 |\n", page)

    def test_keeps_handwritten_and_ai_solutions_apart(self) -> None:
        # Arrange
        self.add("solutions-ai/go/year2025/day01/main.go")
        # Act
        page, _ = self.generate()
        # Assert
        handwritten, ai = page.split("## AI\n")
        self.assertIn("## Handwritten\n\nNothing here yet.", handwritten)
        self.assertIn("| Go | 1 |\n", ai)

    def test_warns_about_a_language_without_recognisable_days(self) -> None:
        # Arrange
        self.add("solutions/roc/twenty-two/first.roc")
        # Act
        _, warnings = self.generate()
        # Assert
        self.assertIn("No days found in solutions/roc", warnings)


if __name__ == "__main__":
    unittest.main()
