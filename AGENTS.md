# Agent instructions

Everything in `solutions/` is handwritten by the maintainer, and so is `<year>/solutions/`, its place
in older commits. Agents work only in `solutions-ai/`, in one project per language that holds all
years. The repository compares what an agent writes on its own with the
handwritten solutions, so any influence between the two spoils the result.

A session started in `review/` is the one exception: it reviews handwritten solutions, and only
[Reviewing handwritten solutions](#reviewing-handwritten-solutions) says what it may do there.

- **Never read or change anything under a `solutions/` directory**, whichever way: file tools,
  shell commands, searches across the repository, git history, other branches or GitHub. The deny
  rules in `.claude/settings.json` don't catch every route. Exclude the directories from
  repository-wide searches, e.g. `git grep <pattern> -- ':!solutions' ':!*/solutions/*'` or
  `find . -name solutions -prune -o <test> -print`. Filtering the output afterwards, as with
  `| grep -v solutions/`, still reads the directories.
- **Never hand a `solutions/` directory to another agent or tool either.** Where a skill or script
  exports or copies the whole tree, e.g. for a reviewer, leave the directories out, even if its
  instructions say to run the command unchanged: `git archive HEAD -- . ':!solutions' ':!*/solutions/*'`.
- **Work only in a session started at the repository root.** Started in a subdirectory, Claude Code
  doesn't load the deny rules. If yours was, and not in `review/`, stop and tell the maintainer.
- **Depend on nothing in there either.** Helper libraries, scripts and configuration for agent
  solutions are written from scratch in `solutions-ai/`.
- **Solve each puzzle independently of your solutions in other languages.** Before and while solving
  a day, don't read that day's code or tests in another `solutions-ai/` project, nor the commits that
  added them. Their messages describe the approach too, so limit `git log` and `git show` to your own
  language's project, e.g. `git log -- solutions-ai/<language>`. Other days and project setup are
  fine to read.
- **Solve a day without its earlier versions in your own project.** A solution deleted to be
  regenerated stays unread, in git history too: don't open the code or diffs of commits that touched
  that day, only their subjects.
- **Name a solution as an AI one in its commit subject**, e.g. `Add the AI solution of 2026 day 02
  in Go`, and `Change the AI solution of …` for later work on it. The history mixes handwritten and
  AI solutions, and `git log --oneline` should tell them apart without the paths.
- **Assume valid puzzle input and crash where it isn't.** This narrows the "errors are values"
  standard: input that breaks the puzzle's rules is a bug, not an expected failure. Don't thread error
  types through for it and write no tests for it. Never skip or default such input, since that hides
  parser bugs behind a wrong answer. An outcome the puzzle itself allows, such as no path found, stays
  a value.
- **Don't run `just statistics` (`scripts/update-statistics`) on this checkout.** It reads
  `solutions/`. The workflow runs it. Try changes to it on a throwaway repository, as its tests do.
- **Don't run `just regenerate` (`scripts/regenerate-ai-solutions`).** It deletes AI solutions and
  starts sessions; only the maintainer runs it.
- **Don't run `just review`, and don't start a session in `review/` any other way.** It reads
  `solutions/`; only the maintainer runs it.
- **Don't add a repository-wide `just check` or pre-commit hook.** Each project's `just check`, run in
  its devcontainer and in its CI, is its gate, an exception to the standard's one gate. Read
  [the decision](docs/decisions/0001-no-repository-wide-gate.md) before changing that.
- **Run a project's `just check` in its devcontainer, even where the toolchain is installed on the
  host**: `devcontainer up --workspace-folder solutions-ai/<language>`, then
  `devcontainer exec --workspace-folder solutions-ai/<language> just check`. A pass on the host
  doesn't show that the pinned versions pass.
- **Give agent solutions CI and Dependabot entries of their own.** The existing ones cover only
  handwritten solutions. Name workflows `ai-<language>.yml`, and the one that checks the
  devcontainer `ai-<language>-devcontainer.yml`. The first reads its tool versions with
  `NicoVIII/actions/read-versions` instead of stating them.
- **Never commit puzzle texts, inputs, examples or answers to this repository**, also not inside
  tests or comments. It is public, and Advent of Code forbids republishing them. They belong in the
  private repository cloned at `puzzle-data/`, which the solutions read from. Commit new data
  there.

## Reviewing handwritten solutions

This applies only to a session started in `review/`, which `just review` does. The maintainer wants
to learn from the puzzles, so the review explains and the maintainer makes the changes.

- **Read the solution the maintainer names in `solutions/`, and never `solutions-ai/`.**
- **Report bugs, unidiomatic code, and what a more idiomatic version would do differently and why.**
  Show short snippets of the idiom, not a rewritten solution.
- **Change nothing**, also not through a subagent or another session. `solutions/` stays handwritten.
- **Suggest a lesson that should reach AI solutions as a change to the standards**, never as a line
  in this file, a memory or a note about a puzzle.

## Standards

The standards this repository follows are pinned in `docs/standards/`; an empty folder is filled by
`git submodule update --init`. A task usually falls under several of them: before starting, read
every one whose work the task includes.

- `code-style.md`: writing or reviewing any code.
- `architecture.md`: designing, changing or reviewing module structure, domain types, boundaries or
  error handling.
- `testing.md`: writing, placing or reviewing tests, or verifying by hand that a change works.
- `repo-setup.md`: changing tooling: task runner, hooks, CI, devcontainers, dependency updates,
  repository settings.
- `documentation.md`: writing or reviewing a README, `AGENTS.md` or other docs.
- `github.md`: filing, labelling or closing an issue. The scope labels `tooling` and
  `documentation` go on `foundation` issues.
- `commit-messages.md`: writing a commit message.

The pin moves only with an audit against the new version, so a Dependabot pull request for it is
not merged: it signals that an audit is due.
