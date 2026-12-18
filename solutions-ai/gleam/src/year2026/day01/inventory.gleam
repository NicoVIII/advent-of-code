import gleam/dict
import gleam/int
import gleam/list
import gleam/option
import gleam/string

/// The ID number on a container, naming the type of thing it holds.
pub type ContainerId {
  ContainerId(Int)
}

pub fn parse(input: String) -> List(ContainerId) {
  input
  |> string.trim_end
  |> string.split("\n")
  |> list.map(parse_id)
}

fn parse_id(line: String) -> ContainerId {
  let assert Ok(id) = int.parse(line) as { "Not a container ID: " <> line }
  ContainerId(id)
}

/// Pairs each ID with how often it appears, from least to most common.
fn rank_by_count(ids: List(ContainerId)) -> List(#(ContainerId, Int)) {
  ids
  |> list.fold(dict.new(), fn(counts, id) {
    dict.upsert(counts, id, fn(count) { option.unwrap(count, 0) + 1 })
  })
  |> dict.to_list
  |> list.sort(fn(a, b) { int.compare(a.1, b.1) })
}

/// Crashes when the fourth ID is as common as the third, because then the
/// puzzle has no single answer.
fn first_three(ranked: List(#(ContainerId, Int))) -> List(ContainerId) {
  case ranked {
    [a, b, c] -> [a.0, b.0, c.0]
    [a, b, c, d, ..] if c.1 != d.1 -> [a.0, b.0, c.0]
    _ -> panic as "The three IDs to pick are not unique"
  }
}

fn product(ids: List(ContainerId)) -> Int {
  list.fold(ids, 1, fn(acc, id) {
    let ContainerId(value) = id
    acc * value
  })
}

pub fn most_common_product(ids: List(ContainerId)) -> Int {
  ids |> rank_by_count |> list.reverse |> first_three |> product
}

pub fn least_common_product(ids: List(ContainerId)) -> Int {
  ids |> rank_by_count |> first_three |> product
}
