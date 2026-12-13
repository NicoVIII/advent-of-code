import cli
import gleam/int
import year2026/day02/robot

/// Solves both parts, with one answer per line.
pub fn solve(input: String) -> String {
  let program = robot.parse(input)
  int.to_string(robot.travel(program))
  <> "\n"
  <> int.to_string(robot.travel(robot.rearrange(program)))
}

pub fn main() -> Nil {
  cli.run(solve)
}
