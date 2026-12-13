import gleam/function
import gleam/int
import gleam/list
import gleam/string
import solutionbase
import waypoint.{type Waypoint, Red}

fn parse(input: String) -> Result(List(Waypoint), _) {
  input
  |> string.split("")
  |> list.try_map(waypoint.from_string)
}

fn part1_exec(data: List(Waypoint)) -> String {
  data
  |> list.fold(#(Red, 0), fn(state, next_waypoint) {
    let #(current_waypoint, total_distance) = state
    let distance =
      waypoint.distance_to_next(current_waypoint, next: next_waypoint)
    #(next_waypoint, total_distance + distance)
  })
  |> fn(result) { result.1 }
  |> int.to_string
}

pub fn part1(input: String) -> String {
  case parse(input) {
    Ok(parsed_data) -> part1_exec(parsed_data)
    Error(Nil) -> panic as "Failed to parse input."
  }
}

pub fn main() -> Nil {
  solutionbase.run(function.identity, part1, fn(_data) { "-" })
}
