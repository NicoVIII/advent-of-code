import gleam/dict.{type Dict}
import gleam/int
import gleam/list
import gleam/string

/// The color of a waypoint, and the instruction to go to the next one of it.
pub type Color {
  Red
  Orange
  Yellow
  Green
  Blue
  Violet
}

const colors = [Red, Orange, Yellow, Green, Blue, Violet]

pub fn parse(input: String) -> List(Color) {
  input
  |> string.trim_end
  |> string.to_graphemes
  |> list.map(parse_color)
}

fn parse_color(letter: String) -> Color {
  case letter {
    "r" -> Red
    "o" -> Orange
    "y" -> Yellow
    "g" -> Green
    "b" -> Blue
    "v" -> Violet
    _ -> panic as { "Not a color: " <> letter }
  }
}

fn position(color: Color) -> Int {
  case color {
    Red -> 0
    Orange -> 1
    Yellow -> 2
    Green -> 3
    Blue -> 4
    Violet -> 5
  }
}

/// How far the robot travels from a waypoint of color `from` to the next one
/// of color `to`: a full round of 6 when both are the same.
fn distance(from: Color, to: Color) -> Int {
  { position(to) - position(from) + 5 } % 6 + 1
}

/// The total distance the robot travels following the program, starting at a
/// red waypoint.
pub fn distance_travelled(program: List(Color)) -> Int {
  let #(_, total) =
    list.fold(program, #(Red, 0), fn(state, next) {
      let #(at, total) = state
      #(next, total + distance(at, next))
    })
  total
}

fn furthest_left(at: Color, left: Dict(Color, Int)) -> Result(Color, Nil) {
  colors
  |> list.filter(fn(color) { dict.has_key(left, color) })
  |> list.max(fn(a, b) { int.compare(distance(at, a), distance(at, b)) })
}

fn take(left: Dict(Color, Int), color: Color) -> Dict(Color, Int) {
  case dict.get(left, color) {
    Ok(1) -> dict.delete(left, color)
    Ok(count) -> dict.insert(left, color, count - 1)
    Error(Nil) -> panic as "Took a color that is not left"
  }
}

fn pick_furthest(
  at: Color,
  left: Dict(Color, Int),
  picked: List(Color),
) -> List(Color) {
  case furthest_left(at, left) {
    Error(Nil) -> list.reverse(picked)
    Ok(next) -> pick_furthest(next, take(left, next), [next, ..picked])
  }
}

/// Rearranges the program so that, starting at a red waypoint, each
/// instruction is the one left that moves the robot the furthest.
pub fn rearrange(program: List(Color)) -> List(Color) {
  let counts =
    program
    |> list.group(fn(color) { color })
    |> dict.map_values(fn(_, same) { list.length(same) })
  pick_furthest(Red, counts, [])
}
