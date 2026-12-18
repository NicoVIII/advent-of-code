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

fn prepare(input: List(Id)) -> List(#(Id, Int)) {
  list.group(input, function.identity)
  |> dict.map_values(fn(_, id_list) { list.length(id_list) })
  |> dict.to_list
}

pub fn preprocess(input: String) -> List(#(Id, Int)) {
  case parse(input) {
    Ok(parsed_data) -> prepare(parsed_data)
    Error(Nil) -> panic as "Failed to parse input."
  }
}

fn multiply_candidates(candidates: List(#(Id, Int))) -> String {
  candidates
  |> list.take(3)
  |> list.fold(1, fn(result, entry) {
    entry.0 |> id.to_int |> int.multiply(result)
  })
  |> int.to_string
}

pub fn part1(data: List(#(Id, Int))) -> String {
  data
  |> list.sort(fn(a, b) { int.compare(a.1, b.1) |> order.negate })
  |> multiply_candidates
}

pub fn part2(data: List(#(Id, Int))) -> String {
  data
  |> list.sort(fn(a, b) { int.compare(a.1, b.1) })
  |> multiply_candidates
}

pub fn main() -> Nil {
  solutionbase.run(preprocess, part1, part2)
}
