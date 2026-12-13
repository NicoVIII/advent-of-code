// Package robot measures how far a program takes a robot along a line of colored waypoints.
package robot

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// pattern is the order in which the colors of the waypoints repeat.
const pattern = "roygbv"

// Color is the color of a waypoint, as its position in the pattern.
type Color int

// start is the color of the waypoint the robot starts at.
const start Color = 0

// distanceTo is how far the next waypoint of a color is away. The robot always moves, so reaching
// the same color again takes a whole pattern.
func (from Color) distanceTo(to Color) int {
	distance := int(to - from)
	if distance <= 0 {
		distance += len(pattern)
	}
	return distance
}

// Program lists the colors of the waypoints the robot goes to.
type Program []Color

// ParseProgram reads a program with one letter per color.
func ParseProgram(letters string) (Program, error) {
	var program Program
	for index, letter := range letters {
		color := strings.IndexRune(pattern, letter)
		if color < 0 {
			return nil, fmt.Errorf("position %d: unknown color %q", index+1, letter)
		}
		program = append(program, Color(color))
	}
	return program, nil
}

// Distance is how far the program takes the robot from the start.
func (program Program) Distance() int {
	total := 0
	position := start
	for _, color := range program {
		total += position.distanceTo(color)
		position = color
	}
	return total
}

// Rearrange reorders the program so that every instruction moves the robot as far as the remaining
// ones allow.
//
// The furthest color is always the current one, followed by the others backwards through the
// pattern. The robot therefore uses up one color after the other, in the order of their distance
// from the start, which makes this a sort.
func (program Program) Rearrange() Program {
	return slices.SortedFunc(slices.Values(program), func(a, b Color) int {
		return cmp.Compare(start.distanceTo(b), start.distanceTo(a))
	})
}
