import gleam/int
import gleam/list
import gleam/order
import gleam/string
import solutionbase
import waypoint.{type Waypoint, Red}

fn parse(input: String) -> Result(List(Waypoint), _) {
  input
  |> string.split("")
  |> list.try_map(waypoint.from_string)
}

pub fn preprocess(input: String) -> List(Waypoint) {
  case parse(input) {
    Ok(parsed_data) -> parsed_data
    Error(Nil) -> panic as "Failed to parse input."
  }
}

fn calculate_distance(data: List(Waypoint)) -> Int {
  data
  |> list.fold(#(Red, 0), fn(state, next_waypoint) {
    let #(current_waypoint, total_distance) = state
    let distance =
      waypoint.distance_to_next(current_waypoint, next: next_waypoint)
    #(next_waypoint, total_distance + distance)
  })
  |> fn(result) { result.1 }
}

pub fn part1(data: List(Waypoint)) -> String {
  calculate_distance(data)
  |> int.to_string
}

pub fn part2(data: List(Waypoint)) -> String {
  // Rearrange list
  list.sort(data, fn(a, b) {
    // Red first, rest negated
    case a, b {
      Red, Red -> order.Eq
      Red, _ -> order.Lt
      _, Red -> order.Gt
      _, _ -> waypoint.compare(a, b) |> order.negate
    }
  })
  |> calculate_distance
  |> int.to_string
}

pub fn main() -> Nil {
  solutionbase.run(preprocess, part1, part2)
}
