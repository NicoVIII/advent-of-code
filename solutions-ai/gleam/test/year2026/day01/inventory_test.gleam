import gleam/int
import gleam/list
import gleam/string
import qcheck
import year2026/day01/inventory.{FewerThanThreeIds, InvalidId, TiedForThirdPlace}

fn inventory(ids: List(Int)) -> inventory.Inventory {
  let document = ids |> list.map(int.to_string) |> string.join("\n")
  let assert Ok(inventory) = inventory.parse(document)
  inventory
}

/// Strictly increasing, so that no IDs tie.
fn container_counts() -> qcheck.Generator(List(Int)) {
  use steps <- qcheck.map(qcheck.generic_list(
    elements_from: qcheck.bounded_int(1, 4),
    length_from: qcheck.bounded_int(3, 10),
  ))
  list.scan(steps, 0, int.add)
}

/// Different for each index below 11 and not in the order of the indexes.
fn id_at(index: Int) -> Int {
  index * 7 % 11 + 1
}

pub fn multiplies_the_three_ids_at_each_end_test() {
  use counts <- qcheck.given(container_counts())
  let ids = list.index_map(counts, fn(_, index) { id_at(index) })
  // Transposing mixes the containers of different IDs
  let containers =
    list.map2(ids, counts, list.repeat) |> list.transpose |> list.flatten

  let inventory = inventory(containers)

  assert inventory.multiply_least_common(inventory)
    == Ok(int.product(list.take(ids, 3)))
  assert inventory.multiply_most_common(inventory)
    == Ok(int.product(list.take(list.reverse(ids), 3)))
}

pub fn accepts_ties_within_the_three_test() {
  let inventory = inventory([2, 3, 5, 7, 7])

  assert inventory.multiply_least_common(inventory) == Ok(30)
}

pub fn rejects_ties_for_the_third_place_test() {
  let inventory = inventory([2, 3, 5, 7, 7])

  assert inventory.multiply_most_common(inventory) == Error(TiedForThirdPlace)
}

pub fn rejects_fewer_than_three_ids_test() {
  let inventory = inventory([2, 3, 3])

  assert inventory.multiply_most_common(inventory) == Error(FewerThanThreeIds)
  assert inventory.multiply_least_common(inventory) == Error(FewerThanThreeIds)
}

pub fn rejects_invalid_ids_test() {
  use line <- list.each(["", "x", "-5", "1 2"])

  assert inventory.parse("1\n" <> line <> "\n2") == Error(InvalidId(line))
}
