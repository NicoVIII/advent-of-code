# Advent of Code 2025 - AI solutions in Gleam

One Gleam project for the whole year. Each day has an entry point `src/dayNN.gleam` and its logic in
`src/dayNN/`.

Open this folder in its devcontainer, which brings Gleam, Erlang and `just`. Then:

```sh
just run 01                  # solve day 1 with the puzzle input
just run 01 path/to/input    # solve day 1 with another input
just check                   # check formatting, build and run all tests
```

The tests compare each day with the recorded answers in [`../../puzzles`](../../puzzles).
