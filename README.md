# Advent of Code

This repository holds my solutions to the [Advent of Code](https://adventofcode.com/) puzzles.

Solutions are moving from one project per year and language to one project per language that holds all years:

* `solutions/<language>` is the new structure, e.g. `solutions/gleam`.
* `<year>/solutions/<language>` is the old one, for everything not moved yet. `2022/solutions/rust/03` is the solution to the third day of 2022, written in Rust.

## Handwritten and AI solutions

Everything in a `solutions` folder is written by me, by hand. Solutions written by an AI agent are kept apart in the top-level `solutions-ai`, one project per language that holds all years: `solutions-ai/gleam` holds the agent's Gleam solutions. They are an experiment to see how an agent solves the puzzles with my coding standards and without access to my solutions.

## Puzzle data

Puzzle texts, inputs and expected outputs are not part of this repository, because Advent of Code [asks not to republish them](https://adventofcode.com/about). They are in a private repository, and the `inputs`, `outputs` and `puzzles` folders are symlinks into a clone of it:

```sh
git clone https://github.com/NicoVIII/advent-of-code-data.git puzzle-data
```

Without access to it, put your own data into `puzzle-data`, e.g. `puzzle-data/2025/puzzles/01/puzzle-input.txt`. The tests need it.

In CI the workflows clone it with a read-only deploy key, stored as `PUZZLE_DATA_KEY` in both the Actions and the Dependabot secrets. Changed data alone doesn't start a workflow, so start it by hand from the Actions tab.

## Finished years

- ... None yet :(

## Repository structure

![Diagram](images/diagram.svg)
