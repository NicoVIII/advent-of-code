import gleam/option.{Some}
import gleeunit

import day01
import testbase.{Solution}

pub fn testset_test() {
  testbase.run_for_testset(
    day01.preprocess,
    Some(day01.part1),
    Some(day01.part2),
    Solution(year: "2026", day: "01"),
  )
}

pub fn main() {
  gleeunit.main()
}
