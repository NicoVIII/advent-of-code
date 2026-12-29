# List the recipes
default:
    @just --list

# Run the checks of the scripts. Each project has its own, see docs/decisions/0001-no-repository-wide-gate.md
check: check-scripts

# Check formatting, vet and test the scripts
[working-directory('scripts')]
check-scripts:
    @unformatted="$(gofmt -l .)"; echo "$unformatted"; test -z "$unformatted"
    go vet ./...
    go test -count=1 ./...

# Write docs/statistics.md, which reads solutions: agents don't run it, see AGENTS.md
[working-directory('scripts')]
statistics:
    go run ./update-statistics

# Regenerate AI solutions, all puzzles listed in the script or e.g. `just regenerate gleam/2026/01`
[working-directory('scripts')]
regenerate *puzzles:
    go run ./regenerate-ai-solutions {{ puzzles }}

# Start a session that reviews handwritten solutions, once they are committed: agents don't run it, see AGENTS.md
[working-directory('review')]
review:
    @changes="$(git status --porcelain -- ../solutions)" && if [ -n "$changes" ]; then echo "Commit the solutions before their review:"; echo "$changes"; exit 1; fi
    claude
