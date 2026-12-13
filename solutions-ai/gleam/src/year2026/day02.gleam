import cli
import gleam/int
import gleam/result
import year2026/day02/robot

fn describe_parse_error(error: robot.ParseError) -> String {
  let robot.UnknownColor(letter) = error
  "Unknown color: \"" <> letter <> "\""
}

/// Solves both parts, with one answer per line.
pub fn solve(input: String) -> Result(String, String) {
  use program <- result.map(
    robot.parse(input) |> result.map_error(describe_parse_error),
  )
  int.to_string(robot.travel(program))
  <> "\n"
  <> int.to_string(robot.travel(robot.rearrange(program)))
}

pub fn main() -> Nil {
  cli.run(solve)
}
