import gleam/option.{Some}
import gleeunit

import day03
import testbase.{Solution}

pub fn testset_test() {
  testbase.run_for_testset(
    day03.parse,
    Some(day03.solve_part1),
    option.None,
    solution: Solution(year: "2025", day: "03"),
  )
}

pub fn main() {
  gleeunit.main()
}
