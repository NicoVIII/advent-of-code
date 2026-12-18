import gleam/string
import puzzle_data
import year2026/day01

fn read(file: String) -> String {
  puzzle_data.read("2026", "01", file)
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
