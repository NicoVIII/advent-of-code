# Advent of Code - AI solutions in Go

One Go module for all years. Each day is a program in `yearYYYY/dayNN/`, with its logic in packages
below that. They share the command line handling in `internal/cli`, and their tests read puzzle data
with `internal/puzzledata`.

Open this folder in its devcontainer, which brings Go and `just`. Then:

```sh
just run 2026 01                  # solve day 1 of 2026 with the puzzle input
just run 2026 01 path/to/input    # solve it with another input
just check                        # check formatting, vet and run all tests
```

The puzzle inputs and the recorded answers the tests compare with are read from `puzzle-data`, see
[Puzzle data](../../README.md#puzzle-data).
