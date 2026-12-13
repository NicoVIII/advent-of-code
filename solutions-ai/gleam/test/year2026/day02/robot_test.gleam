import gleam/int
import gleam/list
import gleam/string
import qcheck
import year2026/day02/robot.{UnknownColor}

const pattern = ["r", "o", "y", "g", "b", "v"]

fn program(letters: List(String)) -> robot.Program {
  let assert Ok(program) = robot.parse(string.concat(letters))
  program
}

fn letters() -> qcheck.Generator(List(String)) {
  qcheck.generic_list(
    elements_from: {
      use index <- qcheck.map(qcheck.bounded_int(0, 5))
      let assert [letter, ..] = list.drop(pattern, index)
      letter
    },
    length_from: qcheck.bounded_int(0, 12),
  )
}

/// Moves waypoint by waypoint and returns the distance to the next waypoint of
/// the color, together with the waypoints ahead from there.
fn walk(ahead: List(String), to: String) -> #(Int, List(String)) {
  let assert [next, ..rest] = ahead
  let ahead = list.append(rest, [next])
  case next == to {
    True -> #(1, ahead)
    False -> {
      let #(distance, ahead) = walk(ahead, to)
      #(distance + 1, ahead)
    }
  }
}

/// The waypoints ahead of the red one the robot starts at.
const ahead_of_start = ["o", "y", "g", "b", "v", "r"]

fn walk_all(ahead: List(String), letters: List(String)) -> Int {
  case letters {
    [] -> 0
    [letter, ..rest] -> {
      let #(distance, ahead) = walk(ahead, letter)
      distance + walk_all(ahead, rest)
    }
  }
}

/// Picks the furthest of the remaining instructions before every move.
fn walk_furthest(ahead: List(String), letters: List(String)) -> Int {
  let furthest =
    list.max(letters, fn(a, b) {
      int.compare(walk(ahead, a).0, walk(ahead, b).0)
    })
  case furthest {
    Error(Nil) -> 0
    Ok(letter) -> {
      let #(before, after) = list.split_while(letters, fn(l) { l != letter })
      let #(distance, ahead) = walk(ahead, letter)
      distance + walk_furthest(ahead, list.append(before, list.drop(after, 1)))
    }
  }
}

pub fn travels_as_far_as_walking_test() {
  use letters <- qcheck.given(letters())

  assert robot.travel(program(letters)) == walk_all(ahead_of_start, letters)
}

pub fn rearranged_always_moves_furthest_test() {
  use letters <- qcheck.given(letters())

  assert robot.travel(robot.rearrange(program(letters)))
    == walk_furthest(ahead_of_start, letters)
}

pub fn rejects_unknown_colors_test() {
  use letter <- list.each(["x", "R", " ", "\n"])

  assert robot.parse("r" <> letter <> "b") == Error(UnknownColor(letter))
}
