# Advent of Code - AI solutions in Gleam

One Gleam project for all years. Each day has an entry point `src/yearYYYY/dayNN.gleam` and its logic
in `src/yearYYYY/dayNN/`. They share the command line handling in `src/cli.gleam`, and their tests
read puzzle data with `test/puzzle_data.gleam`.

Open this folder in its devcontainer, which brings Gleam, Erlang and `just`. Then:

```sh
just run 2026 01                  # solve day 1 of 2026 with the puzzle input
just run 2026 01 path/to/input    # solve it with another input
just check                        # check formatting, build and run all tests
```

The puzzle inputs and the recorded answers the tests compare with are read from `puzzle-data`, see
[Puzzle data](../../README.md#puzzle-data).
