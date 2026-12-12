import argv
import gleam/int
import gleam/io
import gleam/result
import simplifile
import year2025/day01/safe

/// The answers to both parts, one per line.
pub fn solve(input: String) -> Result(String, safe.ParseError) {
  use rotations <- result.map(safe.parse_document(input))
  int.to_string(safe.count_stops_at_zero(rotations))
  <> "\n"
  <> int.to_string(safe.count_clicks_at_zero(rotations))
  <> "\n"
}

fn describe_parse_error(error: safe.ParseError) -> String {
  "Line "
  <> int.to_string(error.line)
  <> " is not a rotation: \""
  <> error.text
  <> "\""
}

fn solve_file(path: String) -> Result(String, String) {
  use input <- result.try(
    simplifile.read(path)
    |> result.map_error(fn(error) {
      "Cannot read " <> path <> ": " <> simplifile.describe_error(error)
    }),
  )
  solve(input) |> result.map_error(describe_parse_error)
}

@external(erlang, "erlang", "halt")
fn exit(status: Int) -> Nil

pub fn main() -> Nil {
  let outcome = case argv.load().arguments {
    [path] -> solve_file(path)
    _ -> Error("Usage: gleam run --module year2025/day01 -- <input file>")
  }
  case outcome {
    Ok(answers) -> io.print(answers)
    Error(message) -> {
      io.println_error(message)
      exit(1)
    }
  }
}
