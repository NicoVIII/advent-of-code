# Contributing

Pull requests are welcome for the tooling: the scripts in `scripts`, the devcontainers, CI and the
docs.

The solutions take no pull requests. Those in `solutions` are the maintainer's own, and those in
`solutions-ai` are written by an agent alone, since the repository compares the two. Feedback on the
handwritten solutions and their style is welcome in
[Discussions](https://github.com/NicoVIII/advent-of-code/discussions), though: a convincing case
for a better way changes the solution and shapes the code style further.

## Setup

1. Clone the repository with its submodule, which holds the pinned [standards](docs/standards):

   ```sh
   git clone --recurse-submodules https://github.com/NicoVIII/advent-of-code.git
   ```

   In a clone without it, run `git submodule update --init`.
2. Get the puzzle data into `puzzle-data`, as [Puzzle data](README.md#puzzle-data) describes. The
   scripts don't need it, the tests of the solutions do.
3. Open the folder you work on in its devcontainer, which brings the toolchain at the pinned
   versions: the repository root for the scripts, `solutions-ai/<language>` for a project of AI
   solutions. Without the devcontainer, install the versions its `.devcontainer/devcontainer.json`
   names.

## Checks

Each project has its own `just check`, run from its folder in its devcontainer. There is no
repository-wide check and no pre-commit hook ([decision](docs/decisions/0001-no-repository-wide-gate.md)).

- Scripts: `just check` at the repository root.
- AI solutions: `just check` in `solutions-ai/<language>`, see the project's README:
  [Gleam](solutions-ai/gleam/README.md), [Go](solutions-ai/go/README.md).

Code follows the [standards](docs/standards) the repository pins, commit messages included.

## Landing a change

Open a pull request against `main`. The CI workflow of each project the change touches runs its
`just check`, and a change to a devcontainer also runs the workflow that checks it.

Pull requests from forks don't get the key that clones the puzzle data, so the workflows of the AI
solutions fail there. Run their `just check` locally with your own data and say in the pull request
that it passed.

Pull requests are accepted at the AI levels 0, R and W, but not X. The [AI
policy](https://github.com/NicoVIII/.github/blob/main/AI_POLICY.md) says what that means and how the
maintainer works with AI.
