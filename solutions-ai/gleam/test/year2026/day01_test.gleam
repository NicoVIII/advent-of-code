import gleam/string
import simplifile
import year2026/day01

const puzzle = "../../puzzle-data/2026/puzzles/01/"

fn read(file: String) -> String {
  let assert Ok(content) = simplifile.read(puzzle <> file)
  content
}

pub fn example_test() {
  assert day01.solve(read("example-input.txt"))
    == Ok(string.trim_end(read("example-output.txt")))
}

pub fn puzzle_test() {
  assert day01.solve(read("puzzle-input.txt"))
    == Ok(string.trim_end(read("puzzle-output.txt")))
}
