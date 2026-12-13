import gleam/int
import gleam/list
import gleam/order
import gleam/result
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

pub type ParseError {
  UnknownColor(letter: String)
}

const start = Red

fn parse_color(letter: String) -> Result(Color, ParseError) {
  case letter {
    "r" -> Ok(Red)
    "o" -> Ok(Orange)
    "y" -> Ok(Yellow)
    "g" -> Ok(Green)
    "b" -> Ok(Blue)
    "v" -> Ok(Violet)
    _ -> Error(UnknownColor(letter))
  }
}

pub fn parse(document: String) -> Result(Program, ParseError) {
  document
  |> string.trim_end
  |> string.to_graphemes
  |> list.try_map(parse_color)
  |> result.map(Program)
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
