# Advent of Code

My solutions to the [Advent of Code](https://adventofcode.com/) puzzles, handwritten and by an AI agent.

There is one project per language that holds all years, in `solutions/<language>`, e.g. `solutions/gleam`.

The scripts in `scripts`, which regenerate AI solutions and update the statistics, are written in Go and run with `just`. Open the repository root in its devcontainer, which brings both, or install the versions `.devcontainer/devcontainer.json` names.

To work on the repository, see [CONTRIBUTING.md](CONTRIBUTING.md).

## Handwritten and AI solutions

Everything in `solutions` is written by me, by hand. Solutions written by an AI agent are kept apart in [`solutions-ai`](solutions-ai/README.md), which has the same structure: `solutions-ai/gleam` holds the agent's Gleam solutions. They are an experiment to see how an agent solves the puzzles with my [coding standards](docs/standards) and without access to my solutions.

To learn from a puzzle, I have an agent review my solution with `just review`, which starts a Claude Code session that can read `solutions` but not change it or read `solutions-ai`. It refuses to start while `solutions` has uncommitted changes, so the version without AI influence is always in the history. I make the improvements myself, in a commit of their own. Like `just regenerate`, it needs `claude` on the `PATH`.

To regenerate AI solutions, e.g. after the standards changed, list the puzzles in `scripts/regenerate-ai-solutions/puzzle.go` and run `just regenerate`. It deletes the solutions of all those puzzles first, so no session sees an old one, then gives each puzzle its own fresh Claude Code session; `just regenerate gleam/2026/01` regenerates just one. If it stops at a failed session, rerun it with the puzzles left. It needs `claude` on the `PATH`, which the devcontainer doesn't bring.

## Puzzle data

Puzzle texts, inputs and expected outputs are not part of this repository, because Advent of Code [asks not to republish them](https://adventofcode.com/about). They are in a private repository, which the solutions read from a clone of it at `puzzle-data`:

```sh
git clone https://github.com/NicoVIII/advent-of-code-data.git puzzle-data
```

Without access to it, put your own data into `puzzle-data`, e.g. `puzzle-data/2025/01/puzzle-input.txt`. The tests need it.

In CI the workflows clone it with a read-only deploy key, stored as `PUZZLE_DATA_KEY` in both the Actions and the Dependabot secrets. Changed data alone doesn't start a workflow, so start it by hand from the Actions tab.

## Finished years

- ... None yet :(

## Statistics

[Statistics](docs/statistics.md) shows how many days have a solution and how much code there is, per year and language. A workflow updates it weekly. To do it yourself, run `just statistics`.

## Repository structure

Circles are files, sized by lines of code. Each diagram has its own scale, so sizes can't be compared between the two.

### Handwritten

![Diagram of the handwritten solutions](images/solutions.svg)

### AI

![Diagram of the AI solutions](images/solutions-ai.svg)
