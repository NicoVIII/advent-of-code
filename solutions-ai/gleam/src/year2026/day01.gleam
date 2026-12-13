import cli
import gleam/int
import gleam/result
import year2026/day01/inventory

fn describe_parse_error(error: inventory.ParseError) -> String {
  let inventory.InvalidId(line) = error
  "Invalid ID: \"" <> line <> "\""
}

fn describe_selection_error(error: inventory.SelectionError) -> String {
  case error {
    inventory.FewerThanThreeIds -> "Expected at least three different IDs"
    inventory.TiedForThirdPlace -> "Several IDs tie for the third place"
  }
}

/// Solves both parts, with one answer per line.
pub fn solve(input: String) -> Result(String, String) {
  use inventory <- result.try(
    inventory.parse(input) |> result.map_error(describe_parse_error),
  )
  use most_common <- result.try(
    inventory.multiply_most_common(inventory)
    |> result.map_error(describe_selection_error),
  )
  use least_common <- result.try(
    inventory.multiply_least_common(inventory)
    |> result.map_error(describe_selection_error),
  )
  Ok(int.to_string(most_common) <> "\n" <> int.to_string(least_common))
}

pub fn main() -> Nil {
  cli.run(solve)
}
