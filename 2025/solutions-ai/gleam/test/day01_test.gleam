import day01
import simplifile

fn read_puzzle_file(name: String) -> String {
  let assert Ok(content) = simplifile.read("../../puzzles/01/" <> name)
  content
}

pub fn solves_example_test() {
  let input = read_puzzle_file("example-input.txt")

  let answers = day01.solve(input)

  assert answers == Ok(read_puzzle_file("example-output.txt"))
}

pub fn solves_puzzle_test() {
  let input = read_puzzle_file("puzzle-input.txt")

  let answers = day01.solve(input)

  assert answers == Ok(read_puzzle_file("puzzle-output.txt"))
}
