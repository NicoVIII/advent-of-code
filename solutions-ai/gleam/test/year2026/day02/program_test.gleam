import gleam/list
import qcheck
import year2026/day02/program.{
  type Color, Blue, Green, Orange, Red, Violet, Yellow,
}

fn color() -> qcheck.Generator(Color) {
  qcheck.from_generators(qcheck.return(Red), [
    qcheck.return(Orange),
    qcheck.return(Yellow),
    qcheck.return(Green),
    qcheck.return(Blue),
    qcheck.return(Violet),
  ])
}

fn instructions() -> qcheck.Generator(List(Color)) {
  qcheck.list_from(color())
}

fn count(program: List(Color), color: Color) -> Int {
  list.count(program, fn(other) { other == color })
}

pub fn rearrange_keeps_the_instructions_test() {
  use original <- qcheck.given(instructions())

  // Act
  let rearranged = program.rearrange(original)

  // Assert
  list.each([Red, Orange, Yellow, Green, Blue, Violet], fn(color) {
    assert count(rearranged, color) == count(original, color)
  })
}

pub fn rearrange_ignores_the_original_order_test() {
  use original <- qcheck.given(instructions())

  // Act
  let rearranged = program.rearrange(list.reverse(original))

  // Assert
  assert rearranged == program.rearrange(original)
}

// Picking the furthest instruction each time is also the best order overall,
// so no order of the same instructions travels further.
pub fn rearranged_travels_at_least_as_far_test() {
  use original <- qcheck.given(instructions())

  // Act
  let rearranged = program.rearrange(original)

  // Assert
  assert program.distance_travelled(rearranged)
    >= program.distance_travelled(original)
}
