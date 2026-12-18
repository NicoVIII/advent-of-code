import cli
import gleam/int
import year2026/day01/inventory

pub fn solve(input: String) -> String {
  let ids = inventory.parse(input)
  int.to_string(inventory.most_common_product(ids))
  <> "\n"
  <> int.to_string(inventory.least_common_product(ids))
}

pub fn main() -> Nil {
  cli.run(solve)
}
