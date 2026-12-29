import gleam/int
import gleam/list
import gleam/string
import solutionbase
import waypoint.{type Waypoint, Red}

fn parse(input: String) -> Result(List(Waypoint), _) {
  input
  |> string.to_graphemes
  |> list.try_map(waypoint.from_string)
}

pub fn preprocess(input: String) -> List(Waypoint) {
  let assert Ok(waypoints) = parse(input) as "Failed to parse input."
  waypoints
}

fn calculate_distance(data: List(Waypoint)) -> Int {
  [Red, ..data]
  |> list.window_by_2
  |> list.map(fn(step) {
    let #(current_waypoint, next_waypoint) = step
    waypoint.distance_to_next(current_waypoint, next: next_waypoint)
  })
  |> int.sum
}

pub fn part1(data: List(Waypoint)) -> String {
  calculate_distance(data)
  |> int.to_string
}

pub fn part2(data: List(Waypoint)) -> String {
  // Once a colour is used up, the furthest one left is the closest before it in
  // the cycle. So the greedy order is fixed: furthest from red first.
  let from_red = waypoint.distance_to_next(Red, next: _)
  list.sort(data, fn(a, b) { int.compare(from_red(b), from_red(a)) })
  |> calculate_distance
  |> int.to_string
}

pub fn main() -> Nil {
  solutionbase.run(preprocess, part1, part2)
}
