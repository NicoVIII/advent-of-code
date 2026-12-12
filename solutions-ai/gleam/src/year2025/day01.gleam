import argv
import gleam/int
import gleam/io
import gleam/result
import simplifile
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

fn read(path: String) -> Result(String, String) {
  simplifile.read(path)
  |> result.map_error(fn(error) {
    "Can't read " <> path <> ": " <> simplifile.describe_error(error)
  })
}

fn run(arguments: List(String)) -> Result(String, String) {
  case arguments {
    [path] -> read(path) |> result.try(solve)
    _ -> Error("Expected the path to the puzzle input as only argument")
  }
}

@external(erlang, "erlang", "halt")
fn exit(code: Int) -> Nil

pub fn main() -> Nil {
  case run(argv.load().arguments) {
    Ok(answers) -> io.println(answers)
    Error(message) -> {
      io.println_error(message)
      exit(1)
    }
  }
}
