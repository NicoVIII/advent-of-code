import cli
import gleam/int
import year2025/day01/dial

/// Solves both parts, with one answer per line.
pub fn solve(input: String) -> String {
  let count = dial.parse(input) |> dial.count_zeros
  int.to_string(count.after_rotations)
  <> "\n"
  <> int.to_string(count.on_any_click)
}

pub fn main() -> Nil {
  cli.run(solve)
}
