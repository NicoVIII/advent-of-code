import gleam/list
import gleam/string
import puzzle_data
import year2026/day02

fn read(file: String) -> String {
  puzzle_data.read("2026", "02", file)
}

fn read_lines(file: String) -> List(String) {
  read(file) |> string.trim_end |> string.split("\n")
}

/// Pairs the answers for `<name>-input.txt` with those recorded in
/// `<name>-output.txt`, leaving out the parts recorded as `-`.
fn compared_answers(name: String) -> List(#(String, String)) {
  let input = read(name <> "-input.txt")
  let answers = day02.solve(input) |> string.split("\n")
  list.zip(answers, read_lines(name <> "-output.txt"))
  |> list.filter(fn(pair) { pair.1 != "-" })
}

fn assert_answers(name: String) -> Nil {
  // Arrange & Act
  let compared = compared_answers(name)

  // Assert
  assert compared != []
  list.each(compared, fn(pair) {
    let #(actual, expected) = pair
    assert actual == expected
  })
}

pub fn example1_1_test() {
  assert_answers("example1-1")
}

pub fn example1_2_test() {
  assert_answers("example1-2")
}

pub fn example1_3_test() {
  assert_answers("example1-3")
}

pub fn example1_4_test() {
  assert_answers("example1-4")
}

pub fn example2_1_test() {
  assert_answers("example2-1")
}

pub fn example2_2_test() {
  assert_answers("example2-2")
}

pub fn example2_3_test() {
  assert_answers("example2-3")
}

pub fn example2_4_test() {
  assert_answers("example2-4")
}

pub fn puzzle_test() {
  assert_answers("puzzle")
}
