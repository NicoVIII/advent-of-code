# Agent instructions

Every `solutions/` directory is handwritten by the maintainer: `<year>/solutions/`, and `solutions/`
at the root, where they move over time. Agents work only in `solutions-ai/`, in one project per
language that holds all years. The repository compares what an agent writes on its own with the
handwritten solutions, so any influence between the two spoils the result.

- **Never read or change anything under a `solutions/` directory**, whichever way: file tools,
  shell commands, searches across the repository, git history, other branches or GitHub. The deny
  rules in `.claude/settings.json` don't catch every route. Exclude the directories from
  repository-wide searches, e.g. `git grep <pattern> -- ':!solutions' ':!*/solutions/*'`.
- **Work only in a session started at the repository root.** Started in a subdirectory, Claude Code
  doesn't load the deny rules. If yours was, stop and tell the maintainer.
- **Depend on nothing in there either.** Helper libraries, scripts and configuration for agent
  solutions are written from scratch in `solutions-ai/`.
- **Give agent solutions CI and Dependabot entries of their own.** The existing ones cover only
  handwritten solutions. Name workflows `ai-<language>.yml`.
- **Never commit puzzle texts, inputs, examples or answers to this repository**, also not inside
  tests or comments. It is public, and Advent of Code forbids republishing them. They belong in the
  private repository cloned at `puzzle-data/`, which the `puzzles` folders link to. Commit new data
  there.
