import argv
import gleam/io
import gleam/result
import simplifile

fn read(path: String) -> Result(String, String) {
  simplifile.read(path)
  |> result.map_error(fn(error) {
    "Can't read " <> path <> ": " <> simplifile.describe_error(error)
  })
}

fn solve_file(
  arguments: List(String),
  solve: fn(String) -> Result(String, String),
) -> Result(String, String) {
  case arguments {
    [path] -> read(path) |> result.try(solve)
    _ -> Error("Expected the path to the puzzle input as only argument")
  }
}

@external(erlang, "erlang", "halt")
fn exit(code: Int) -> Nil

/// Solves the puzzle input at the path given as argument and prints the
/// answers. Ends the program with exit code 1 if that fails.
pub fn run(solve: fn(String) -> Result(String, String)) -> Nil {
  case solve_file(argv.load().arguments, solve) {
    Ok(answers) -> io.println(answers)
    Error(message) -> {
      io.println_error(message)
      exit(1)
    }
  }
}
