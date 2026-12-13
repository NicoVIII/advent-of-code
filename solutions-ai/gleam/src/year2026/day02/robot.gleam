import gleam/int
import gleam/list
import gleam/order
import gleam/string

type Color {
  Red
  Orange
  Yellow
  Green
  Blue
  Violet
}

/// The colors of the waypoints to go to, one after the other.
pub opaque type Program {
  Program(colors: List(Color))
}

const start = Red

fn parse_color(letter: String) -> Color {
  case letter {
    "r" -> Red
    "o" -> Orange
    "y" -> Yellow
    "g" -> Green
    "b" -> Blue
    "v" -> Violet
    _ -> panic as { "Unknown color: " <> letter }
  }
}

pub fn parse(document: String) -> Program {
  document
  |> string.trim_end
  |> string.to_graphemes
  |> list.map(parse_color)
  |> Program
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

fn distance(from: Color, to: Color) -> Int {
  case position(to) - position(from) {
    ahead if ahead > 0 -> ahead
    behind -> behind + 6
  }
}

/// The total distance the program takes the robot from a red waypoint.
pub fn travel(program: Program) -> Int {
  list.map2([start, ..program.colors], program.colors, distance)
  |> int.sum
}

/// Reorders the program so that each instruction moves the robot as far as the
/// remaining ones allow.
///
/// Staying on a color is always furthest, and after that the color just before
/// it in the pattern. So the robot uses up one color after the other, going
/// backwards through the pattern, which is the order by distance from the start.
pub fn rearrange(program: Program) -> Program {
  program.colors
  |> list.sort(
    order.reverse(fn(a, b) {
      int.compare(distance(start, a), distance(start, b))
    }),
  )
  |> Program
}
