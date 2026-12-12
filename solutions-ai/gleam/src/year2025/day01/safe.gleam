import gleam/int
import gleam/list
import gleam/result
import gleam/string

const dial_size = 100

const start_position = 50

type Direction {
  Left
  Right
}

pub opaque type Rotation {
  Rotation(direction: Direction, distance: Int)
}

pub type ParseError {
  InvalidRotation(line: Int, text: String)
}

fn parse_distance(text: String) -> Result(Int, Nil) {
  case int.parse(text) {
    Ok(distance) if distance >= 0 -> Ok(distance)
    _ -> Error(Nil)
  }
}

fn parse_rotation(text: String) -> Result(Rotation, Nil) {
  case text {
    "L" <> distance -> parse_distance(distance) |> result.map(Rotation(Left, _))
    "R" <> distance ->
      parse_distance(distance) |> result.map(Rotation(Right, _))
    _ -> Error(Nil)
  }
}

/// Parses one rotation per line. Line numbers in errors start at 1.
pub fn parse_document(document: String) -> Result(List(Rotation), ParseError) {
  document
  |> string.trim_end
  |> string.split("\n")
  |> list.index_map(fn(text, index) {
    parse_rotation(text)
    |> result.replace_error(InvalidRotation(line: index + 1, text:))
  })
  |> result.all
}

fn wrap(position: Int) -> Int {
  let remainder = position % dial_size
  case remainder < 0 {
    True -> remainder + dial_size
    False -> remainder
  }
}

fn rotate(position: Int, rotation: Rotation) -> Int {
  case rotation.direction {
    Left -> wrap(position - rotation.distance)
    Right -> wrap(position + rotation.distance)
  }
}

/// The password by the original method: how many rotations end at 0.
pub fn count_stops_at_zero(rotations: List(Rotation)) -> Int {
  rotations
  |> list.scan(from: start_position, with: rotate)
  |> list.count(fn(position) { position == 0 })
}

fn clicks_at_zero(position: Int, rotation: Rotation) -> Int {
  let clicks_past_zero = case rotation.direction {
    Right -> position
    // Turning left is turning right on the mirrored dial.
    Left -> wrap(-position)
  }
  { clicks_past_zero + rotation.distance } / dial_size
}

/// The password by method 0x434C49434B: how many single clicks reach 0.
pub fn count_clicks_at_zero(rotations: List(Rotation)) -> Int {
  let #(_, clicks) =
    list.map_fold(rotations, start_position, fn(position, rotation) {
      #(rotate(position, rotation), clicks_at_zero(position, rotation))
    })
  int.sum(clicks)
}
