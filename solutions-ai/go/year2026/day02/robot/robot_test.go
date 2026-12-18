package robot

import (
	"math/rand/v2"
	"slices"
	"testing"
	"testing/quick"
)

func programFrom(raw []uint8) []Color {
	program := make([]Color, len(raw))
	for i, value := range raw {
		program[i] = Color(value % colorCount)
	}
	return program
}

func TestGreedyDistanceIgnoresOrder(t *testing.T) {
	property := func(raw []uint8, seed uint64) bool {
		// Arrange
		program := programFrom(raw)
		shuffled := slices.Clone(program)
		rand.New(rand.NewPCG(seed, seed)).Shuffle(len(shuffled), func(i, j int) {
			shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
		})

		// Act
		original, rearranged := GreedyDistance(program), GreedyDistance(shuffled)

		// Assert
		return original == rearranged
	}
	if err := quick.Check(property, nil); err != nil {
		t.Error(err)
	}
}

func TestGreedyDistanceBeatsTheProgramOrder(t *testing.T) {
	property := func(raw []uint8) bool {
		// Arrange
		program := programFrom(raw)

		// Act
		greedy, inOrder := GreedyDistance(program), Distance(program)

		// Assert
		return greedy >= inOrder
	}
	if err := quick.Check(property, nil); err != nil {
		t.Error(err)
	}
}
