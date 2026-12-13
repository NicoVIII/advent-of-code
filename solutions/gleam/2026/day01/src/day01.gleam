import gleam/dict
import gleam/function
import gleam/int
import gleam/list
import gleam/order
import gleam/result
import gleam/string
import solutionbase

import id.{type Id}

fn parse(input: String) -> Result(List(Id), _) {
  string.split(input, "\n")
  |> list.try_map(fn(el) {
    use int_value <- result.try(int.parse(el))
    id.new(int_value)
  })
}

fn part1_exec(input: String) -> Result(String, _) {
  use data <- result.try(parse(input))
  data
  |> list.group(function.identity)
  |> dict.map_values(fn(_, id_list) { list.length(id_list) })
  |> dict.to_list
  |> list.sort(fn(a, b) { int.compare(a.1, b.1) |> order.negate })
  |> list.take(3)
  |> list.fold(1, fn(result, entry) {
    entry.0 |> id.value |> int.multiply(result)
  })
  |> int.to_string
  |> Ok
}

pub fn part1(input: String) -> String {
  case part1_exec(input) {
    Ok(result) -> result
    Error(_) -> panic as "Failed to execute part1"
  }
}

pub fn main() -> Nil {
  solutionbase.run(function.identity, part1, fn(_data) { "-" })
}
