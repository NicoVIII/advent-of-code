import gleam/int
import gleam/list
import gleam/string
import qcheck
import year2025/day01/dial.{InvalidRotation, ZeroCount}

/// A turn as its step per click and its number of clicks.
type Turn =
  #(Int, Int)

fn turns() -> qcheck.Generator(List(Turn)) {
  qcheck.generic_list(
    elements_from: qcheck.tuple2(
      qcheck.from_generators(qcheck.constant(-1), [qcheck.constant(1)]),
      // Wide enough for several full circles in one turn
      qcheck.bounded_int(0, 350),
    ),
    length_from: qcheck.bounded_int(1, 30),
  )
}

fn to_line(turn: Turn) -> String {
  case turn {
    #(-1, clicks) -> "L" <> int.to_string(clicks)
    #(_, clicks) -> "R" <> int.to_string(clicks)
  }
}

/// Returns the positions from before the turn up to its last click, latest first.
fn click(position: Int, turn: Turn) -> List(Int) {
  let #(step, clicks) = turn
  list.repeat(step, clicks)
  |> list.fold([position], fn(positions, step) {
    let assert [current, ..] = positions
    [{ current + step + 100 } % 100, ..positions]
  })
}

fn zeros(positions: List(Int)) -> Int {
  list.count(positions, fn(position) { position == 0 })
}

fn count_by_clicking(turns: List(Turn)) -> dial.ZeroCount {
  let #(_, stops, clicks) =
    list.fold(turns, #(50, 0, 0), fn(state, turn) {
      let #(position, stops, clicks) = state
      let assert [end, ..] as positions = click(position, turn)
      let reached = list.take(positions, turn.1)
      #(end, stops + zeros([end]), clicks + zeros(reached))
    })
  ZeroCount(after_rotations: stops, on_any_click: clicks)
}

pub fn counts_like_clicking_one_by_one_test() {
  use turns <- qcheck.given(turns())
  let document = turns |> list.map(to_line) |> string.join("\n")

  let assert Ok(rotations) = dial.parse(document)

  assert dial.count_zeros(rotations) == count_by_clicking(turns)
}

pub fn rejects_invalid_rotations_test() {
  use line <- list.each(["", "X5", "L", "5", "Rx", "R-5", "r5"])

  assert dial.parse("R1\n" <> line <> "\nL1") == Error(InvalidRotation(line))
}
