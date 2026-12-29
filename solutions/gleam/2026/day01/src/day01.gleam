import gleam/dict
import gleam/function
import gleam/int
import gleam/list
import gleam/order.{type Order}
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

type IdCount =
  #(Id, Int)

fn count_ids(input: List(Id)) -> List(IdCount) {
  list.group(input, function.identity)
  |> dict.map_values(fn(_, id_list) { list.length(id_list) })
  |> dict.to_list
}

pub fn preprocess(input: String) -> List(IdCount) {
  let assert Ok(ids) = parse(input) as "Failed to parse input."
  count_ids(ids)
}

fn multiply_first_3(candidates: List(IdCount)) -> String {
  candidates
  |> list.take(3)
  |> list.map(fn(entry) { id.to_int(entry.0) })
  |> int.product
  |> int.to_string
}

fn by_count(entry1: IdCount, entry2: IdCount) -> Order {
  int.compare(entry1.1, entry2.1)
}

pub fn part1(data: List(IdCount)) -> String {
  data
  |> list.sort(order.reverse(by_count))
  |> multiply_first_3
}

pub fn part2(data: List(IdCount)) -> String {
  data
  |> list.sort(by_count)
  |> multiply_first_3
}

pub fn main() -> Nil {
  solutionbase.run(preprocess, part1, part2)
}
