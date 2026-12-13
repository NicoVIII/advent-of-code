import gleam/bool
import gleam/dict
import gleam/int
import gleam/list
import gleam/order.{type Order}
import gleam/result
import gleam/string

/// The ID on each container.
pub opaque type Inventory {
  Inventory(ids: List(Int))
}

pub type ParseError {
  InvalidId(line: String)
}

pub type SelectionError {
  FewerThanThreeIds
  /// Several IDs are equally common, but not all of them fit into the three.
  TiedForThirdPlace
}

fn parse_id(line: String) -> Result(Int, ParseError) {
  use id <- result.try(int.parse(line) |> result.replace_error(InvalidId(line)))
  use <- bool.guard(id < 0, Error(InvalidId(line)))
  Ok(id)
}

pub fn parse(document: String) -> Result(Inventory, ParseError) {
  document
  |> string.trim_end
  |> string.split("\n")
  |> list.try_map(parse_id)
  |> result.map(Inventory)
}

/// Multiplies the three IDs whose numbers of containers come first in the order.
fn multiply_first_three(
  inventory: Inventory,
  compare: fn(Int, Int) -> Order,
) -> Result(Int, SelectionError) {
  let ranked =
    inventory.ids
    |> list.group(by: fn(id) { id })
    |> dict.map_values(fn(_, containers) { list.length(containers) })
    |> dict.to_list
    |> list.sort(fn(a, b) { compare(a.1, b.1) })
  case ranked {
    [_, _, #(_, third), #(_, fourth), ..] if third == fourth ->
      Error(TiedForThirdPlace)
    [#(a, _), #(b, _), #(c, _), ..] -> Ok(a * b * c)
    _ -> Error(FewerThanThreeIds)
  }
}

pub fn multiply_most_common(
  inventory: Inventory,
) -> Result(Int, SelectionError) {
  multiply_first_three(inventory, order.reverse(int.compare))
}

pub fn multiply_least_common(
  inventory: Inventory,
) -> Result(Int, SelectionError) {
  multiply_first_three(inventory, int.compare)
}
