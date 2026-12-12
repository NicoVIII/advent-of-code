import gleam/int
import gleam/list
import gleam/string
import qcheck
import year2025/day01/safe

fn parse(lines: List(String)) -> List(safe.Rotation) {
  let assert Ok(rotations) = safe.parse_document(string.join(lines, "\n"))
  rotations
}

fn moves() -> qcheck.Generator(List(#(String, Int))) {
  qcheck.tuple2(
    qcheck.from_generators(qcheck.return("L"), [qcheck.return("R")]),
    qcheck.bounded_int(0, 350),
  )
  |> qcheck.generic_list(qcheck.bounded_int(1, 20))
}

fn as_rotation(move: #(String, Int)) -> String {
  move.0 <> int.to_string(move.1)
}

fn as_single_clicks(move: #(String, Int)) -> List(String) {
  list.repeat(move.0 <> "1", move.1)
}

pub fn clicks_at_zero_equal_stops_of_single_clicks_test() {
  use moves <- qcheck.given(moves())
  // The leading R0 keeps the document non-empty when all distances are 0.
  let rotations = parse(["R0", ..list.map(moves, as_rotation)])
  let single_clicks = parse(["R0", ..list.flat_map(moves, as_single_clicks)])

  let clicks = safe.count_clicks_at_zero(rotations)

  assert clicks == safe.count_stops_at_zero(single_clicks)
}

pub fn long_rotation_reaches_zero_repeatedly_test() {
  assert safe.count_clicks_at_zero(parse(["R1000"])) == 10
}

pub fn rejects_invalid_rotations_test() {
  use text <- list.each(["X5", "L", "Rfive", "L-5", "", "5"])

  let result = safe.parse_document("R1\n" <> text <> "\nL1")

  assert result == Error(safe.InvalidRotation(line: 2, text:))
}
