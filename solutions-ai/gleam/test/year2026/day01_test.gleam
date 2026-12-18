import gleam/string
import simplifile
import year2026/day01

const puzzle_folder = "../../puzzle-data/2026/puzzles/01/"

fn read(file: String) -> String {
  let assert Ok(content) = simplifile.read(puzzle_folder <> file)
  content
}

fn answers_for(input_file: String) -> String {
  read(input_file) |> day01.solve
}

pub fn example_test() {
  // Arrange
  let expected = read("example-output.txt") |> string.trim_end

  // Act
  let answers = answers_for("example-input.txt")

  // Assert
  assert answers == expected
}

pub fn puzzle_test() {
  // Arrange
  let expected = read("puzzle-output.txt") |> string.trim_end

  // Act
  let answers = answers_for("puzzle-input.txt")

  // Assert
  assert answers == expected
}
