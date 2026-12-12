import gleam/bool
import gleam/int
import gleam/list
import gleam/result
import gleam/string

const size = 100

const start = 50

type Direction {
  Left
  Right
}

/// Opaque, because a distance is never negative.
pub opaque type Rotation {
  Rotation(direction: Direction, distance: Int)
}

pub type ParseError {
  InvalidRotation(line: String)
}

/// How often the dial points at 0.
pub type ZeroCount {
  ZeroCount(after_rotations: Int, on_any_click: Int)
}

fn parse_rotation(line: String) -> Result(Rotation, ParseError) {
  let parsed = case line {
    "L" <> distance -> int.parse(distance) |> result.map(Rotation(Left, _))
    "R" <> distance -> int.parse(distance) |> result.map(Rotation(Right, _))
    _ -> Error(Nil)
  }
  use rotation <- result.try(result.replace_error(parsed, InvalidRotation(line)))
  use <- bool.guard(rotation.distance < 0, Error(InvalidRotation(line)))
  Ok(rotation)
}

pub fn parse(document: String) -> Result(List(Rotation), ParseError) {
  document
  |> string.trim_end
  |> string.split("\n")
  |> list.try_map(parse_rotation)
}

/// Swaps left and right, so that a turn to the left can be treated as one to
/// the right. Applying it twice gives the original position.
fn mirror(position: Int) -> Int {
  { size - position } % size
}

/// Returns the new position and how many clicks pointed the dial at 0.
fn rotate(position: Int, rotation: Rotation) -> #(Int, Int) {
  case rotation.direction {
    Right -> {
      let end = position + rotation.distance
      #(end % size, end / size)
    }
    Left -> {
      let end = mirror(position) + rotation.distance
      #(mirror(end % size), end / size)
    }
  }
}

pub fn count_zeros(rotations: List(Rotation)) -> ZeroCount {
  let #(_, count) =
    list.fold(rotations, #(start, ZeroCount(0, 0)), fn(state, rotation) {
      let #(position, ZeroCount(after_rotations:, on_any_click:)) = state
      let #(position, passed) = rotate(position, rotation)
      let stopped = case position {
        0 -> 1
        _ -> 0
      }
      #(
        position,
        ZeroCount(
          after_rotations: after_rotations + stopped,
          on_any_click: on_any_click + passed,
        ),
      )
    })
  count
}
