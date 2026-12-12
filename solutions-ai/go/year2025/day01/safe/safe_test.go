package safe

import (
	"testing"
	"testing/quick"
)

// findPasswordsByClicking is the slow but obvious way: it moves the dial click by click.
func findPasswordsByClicking(rotations []Rotation) Passwords {
	var passwords Passwords
	position := startPosition
	for _, rotation := range rotations {
		step, clicks := 1, int(rotation)
		if clicks < 0 {
			step, clicks = dialSize-1, -clicks
		}
		for range clicks {
			position = (position + step) % dialSize
			if position == 0 {
				passwords.ZeroClicks++
			}
		}
		if position == 0 {
			passwords.ZeroStops++
		}
	}
	return passwords
}

func TestFindPasswordsMatchesClicking(t *testing.T) {
	matches := func(seeds []int16) bool {
		// Arrange
		rotations := []Rotation{}
		for _, seed := range seeds {
			// Multiples of 10 stop at zero often enough to cover starting from there.
			rotations = append(rotations, Rotation(seed%50*10), Rotation(seed%500))
			rotations = append(rotations, -Rotation(seed%500))
		}

		// Act
		passwords := FindPasswords(rotations)

		// Assert
		return passwords == findPasswordsByClicking(rotations)
	}

	if err := quick.Check(matches, &quick.Config{MaxCount: 1000}); err != nil {
		t.Error(err)
	}
}

func TestParseRotationsRejectsInvalidLines(t *testing.T) {
	// Arrange
	documents := []string{"X5\n", "L\n", "R-5\n", "5\n", "R5\n\nL5\n", "R99999999999\n"}

	for _, document := range documents {
		// Act
		rotations, err := ParseRotations(document)

		// Assert
		if err == nil {
			t.Errorf("ParseRotations(%q) = %v, want an error", document, rotations)
		}
	}
}
