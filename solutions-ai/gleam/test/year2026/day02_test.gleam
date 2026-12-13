import gleam/list
import gleam/string
import simplifile
import year2026/day02

const puzzle = "../../puzzle-data/2026/puzzles/02/"

fn read(file: String) -> String {
  let assert Ok(content) = simplifile.read(puzzle <> file)
  content
}

fn solve(file: String) -> List(String) {
  let assert Ok(answers) = day02.solve(read(file))
  string.split(answers, "\n")
}

/// The recorded answers, with "-" for a part the puzzle gives no answer for.
fn answers(file: String) -> List(String) {
  read(file) |> string.trim_end |> string.split("\n")
}

pub fn part1_examples_test() {
  use number <- list.each(["1", "2", "3", "4"])
  let example = "example1-" <> number

  let assert [expected, "-"] = answers(example <> "-output.txt")
  let assert [actual, _] = solve(example <> "-input.txt")
  assert actual == expected
}

pub fn part2_examples_test() {
  use number <- list.each(["1", "2", "3", "4"])
  let example = "example2-" <> number

  let assert ["-", expected] = answers(example <> "-output.txt")
  let assert [_, actual] = solve(example <> "-input.txt")
  assert actual == expected
}

pub fn puzzle_test() {
  assert solve("puzzle-input.txt") == answers("puzzle-output.txt")
}
