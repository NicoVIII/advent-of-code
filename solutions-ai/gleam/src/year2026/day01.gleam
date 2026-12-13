import cli
import gleam/int
import year2026/day01/inventory

/// Solves both parts, with one answer per line.
pub fn solve(input: String) -> String {
  let inventory = inventory.parse(input)
  int.to_string(inventory.multiply_most_common(inventory))
  <> "\n"
  <> int.to_string(inventory.multiply_least_common(inventory))
}

pub fn main() -> Nil {
  cli.run(solve)
}
