package robot

import (
	"math/rand/v2"
	"slices"
	"testing"
	"testing/quick"
)

func randomProgram(random *rand.Rand) Program {
	// Few colors make programs that lack some of them likely, also the one of the start.
	colors := random.Perm(len(pattern))[:1+random.IntN(len(pattern))]
	program := make(Program, random.IntN(30))
	for index := range program {
		program[index] = Color(colors[random.IntN(len(colors))])
	}
	return program
}

// rearrangeStepwise follows the rule of the puzzle literally: it picks the furthest of the
// remaining instructions before every move.
func rearrangeStepwise(program Program) Program {
	remaining := slices.Clone(program)
	var rearranged Program
	position := start
	for len(remaining) > 0 {
		furthest := 0
		for index, color := range remaining {
			if position.distanceTo(color) > position.distanceTo(remaining[furthest]) {
				furthest = index
			}
		}
		position = remaining[furthest]
		rearranged = append(rearranged, position)
		remaining = slices.Delete(remaining, furthest, furthest+1)
	}
	return rearranged
}

func TestRearrangeAlwaysPicksTheFurthestInstruction(t *testing.T) {
	matches := func(seed uint64) bool {
		// Arrange
		program := randomProgram(rand.New(rand.NewPCG(seed, 0)))
		want := rearrangeStepwise(program)

		// Act
		got := program.Rearrange()

		// Assert
		return slices.Equal(got, want)
	}

	if err := quick.Check(matches, &quick.Config{MaxCount: 1000}); err != nil {
		t.Error(err)
	}
}

func TestParseProgramRejectsUnknownColors(t *testing.T) {
	// Arrange
	programs := []string{"rox", "R", "r o", "r\no"}

	for _, letters := range programs {
		// Act
		program, err := ParseProgram(letters)

		// Assert
		if err == nil {
			t.Errorf("ParseProgram(%q) = %v, want an error", letters, program)
		}
	}
}
