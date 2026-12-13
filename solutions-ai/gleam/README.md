# Advent of Code - AI solutions in Gleam

One Gleam project for all years. Each day has an entry point `src/yearYYYY/dayNN.gleam` and its logic
in `src/yearYYYY/dayNN/`. `src/cli.gleam` holds the command line handling they share.

Open this folder in its devcontainer, which brings Gleam, Erlang and `just`. Then:

```sh
just run 2025 01                  # solve day 1 of 2025 with the puzzle input
just run 2025 01 path/to/input    # solve it with another input
just check                        # check formatting, build and run all tests
```

The puzzle inputs and the recorded answers the tests compare with are read from `puzzle-data`, see
[Puzzle data](../../README.md#puzzle-data).
