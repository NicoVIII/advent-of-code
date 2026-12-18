import cli
import gleam/int
import year2026/day02/program

pub fn solve(input: String) -> String {
  let instructions = program.parse(input)
  int.to_string(program.distance_travelled(instructions))
  <> "\n"
  <> int.to_string(program.distance_travelled(program.rearrange(instructions)))
}

pub fn main() -> Nil {
  cli.run(solve)
}
