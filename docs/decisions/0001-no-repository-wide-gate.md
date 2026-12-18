---
status: accepted
date: 2026-12-18
---

# Each project keeps its own gate, with no repository-wide one

## Context and Problem Statement

The repository-setup standard asks for one gate: a root `just check` that runs every check the repository has, and a lefthook pre-commit hook that runs the checks the staged paths need ([#1](https://github.com/NicoVIII/advent-of-code/issues/1)).

This repository is a set of independent projects: the root scripts, one project per language for the AI solutions in `solutions-ai/`, and the maintainer's handwritten projects in `solutions/`. Each project pins its toolchain in its own devcontainer and is worked on there. Each has its own `just check` and its own CI workflow, which its paths trigger. The projects never change together. The root devcontainer pins only what the root scripts need: Go, `just` and lefthook.

Should the repository have one gate across all projects?

## Considered Options

- A root `just check` and hook that run each project's check natively
- The same, but running each project's check through `devcontainer exec` in that project's devcontainer
- A root devcontainer that pins every project's toolchain
- No repository-wide gate: each project's `just check` and CI are its gate

## Decision Outcome

Chosen option: no repository-wide gate. A project's own `just check`, run in its devcontainer and by its CI workflow, is its gate. The root `just check` covers only what runs on the root toolchain, the scripts. There is no pre-commit hook.

Running the checks natively lost because no single environment has every project's toolchain: the root `check` would pass nowhere, and a hook would fail on any machine that lacks one of them. Going through each devcontainer keeps the versions right, but it needs Docker and a container start on every code commit, only to catch what CI reports minutes later. One root devcontainer for every toolchain would take the pins away from the projects and restructure their setup and CI. Each of these pays a real cost for a gate that nobody runs across projects, because the projects never change together.

### Consequences

- Good, because each project keeps working in its own devcontainer, at the versions it pins, with nothing to install on the host.
- Bad, because nothing stops a commit with a failing check. CI on the default branch is the first place it shows up.
- Bad, because an audit against the standard flags the missing gate again. This record is the answer to it.
- Neutral, because the decision depends on the projects staying independent. If projects start to change together or share code, reconsider it.
