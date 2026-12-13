import gleam/dict
import gleam/int
import gleam/list
import gleam/order.{type Order}
import gleam/string

/// The ID on each container.
pub opaque type Inventory {
  Inventory(ids: List(Int))
}

fn parse_id(line: String) -> Int {
  let assert Ok(id) = int.parse(line)
  id
}

pub fn parse(document: String) -> Inventory {
  document
  |> string.trim_end
  |> string.split("\n")
  |> list.map(parse_id)
  |> Inventory
}

/// Multiplies the three IDs whose numbers of containers come first in the order.
fn multiply_first_three(
  inventory: Inventory,
  compare: fn(Int, Int) -> Order,
) -> Int {
  let ranked =
    inventory.ids
    |> list.group(by: fn(id) { id })
    |> dict.map_values(fn(_, containers) { list.length(containers) })
    |> dict.to_list
    |> list.sort(fn(a, b) { compare(a.1, b.1) })
  case ranked {
    [_, _, #(_, third), #(_, fourth), ..] if third == fourth ->
      panic as "Several IDs tie for the third place"
    [#(a, _), #(b, _), #(c, _), ..] -> a * b * c
    _ -> panic as "Expected at least three different IDs"
  }
}

pub fn multiply_most_common(inventory: Inventory) -> Int {
  multiply_first_three(inventory, order.reverse(int.compare))
}

pub fn multiply_least_common(inventory: Inventory) -> Int {
  multiply_first_three(inventory, int.compare)
}
