import cli
import gleam/int
import year2025/day01/dial

/// Solves both parts, with one answer per line.
pub fn solve(input: String) -> Result(String, String) {
  case dial.parse(input) {
    Ok(rotations) -> {
      let count = dial.count_zeros(rotations)
      Ok(
        int.to_string(count.after_rotations)
        <> "\n"
        <> int.to_string(count.on_any_click),
      )
    }
    Error(dial.InvalidRotation(line)) ->
      Error("Invalid rotation: \"" <> line <> "\"")
  }
}

pub fn main() -> Nil {
  cli.run(solve)
}
