//// Reads the inputs and recorded answers that the tests compare with from the
//// private puzzle-data clone at the repository root.

import simplifile

/// Returns the content of a file of a day's puzzle data, e.g.
/// `read("2026", "01", "example-input.txt")`, and crashes if it can't be read.
pub fn read(year: String, day: String, name: String) -> String {
  let path = "../../puzzle-data/" <> year <> "/puzzles/" <> day <> "/" <> name
  let assert Ok(content) = simplifile.read(path)
  content
}
