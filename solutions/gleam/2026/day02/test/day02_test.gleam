import gleam/function
import gleam/option.{Some}
import gleeunit

import day02
import testbase.{Solution}

pub fn testset_test() {
  testbase.run_for_testset(
    function.identity,
    Some(day02.part1),
    option.None,
    Solution(year: "2026", day: "02"),
  )
}

pub fn main() {
  gleeunit.main()
}
