import argv
import gleam/io
import gleam/string
import simplifile

pub type PuzzleSolution(a) {
  PuzzleSolution
}

pub fn run(
  preprocess: fn(String) -> a,
  solve_part1: fn(a) -> String,
  solve_part2: fn(a) -> String,
) {
  case argv.load().arguments {
    [input_file] -> {
      let assert Ok(input) = simplifile.read(input_file)
      let preprocessed_data = input |> string.trim() |> preprocess()
      io.println("Part 1: " <> solve_part1(preprocessed_data))
      io.println("Part 2: " <> solve_part2(preprocessed_data))
    }
    _ -> io.println("Usage: gleam run -- <input-file>")
  }
}

pub fn run_v2(
  preprocess: fn(String) -> Result(a, String),
  solve_part1: fn(a) -> String,
  solve_part2: fn(a) -> String,
) {
  case argv.load().arguments {
    [input_file] -> {
      case simplifile.read(input_file) {
        Ok(input) -> {
          case preprocess(string.trim(input)) {
            Ok(preprocessed_data) -> {
              io.println("Part 1: " <> solve_part1(preprocessed_data))
              io.println("Part 2: " <> solve_part2(preprocessed_data))
            }
            Error(err) -> io.println("Error during preprocessing: " <> err)
          }
        }
        Error(err) ->
          io.println("Error reading file: " <> simplifile.describe_error(err))
      }
    }
    _ -> io.println("Usage: gleam run -- <input-file>")
  }
}
