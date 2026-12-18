// Package robot measures how far a farm robot travels along a repeating row of colored waypoints.
package robot

import (
	"fmt"
	"strings"
)

// Color is a waypoint color, numbered by its place in the repeating pattern "roygbv".
type Color int

const colorCount = 6

const colorLetters = "roygbv"

// Parse reads a program of color letters and panics on any other letter.
func Parse(input string) []Color {
	letters := strings.TrimSpace(input)
	program := make([]Color, len(letters))
	for i, letter := range letters {
		index := strings.IndexRune(colorLetters, letter)
		if index < 0 {
			panic(fmt.Sprintf("unknown color %q", letter))
		}
		program[i] = Color(index)
	}
	return program
}

// distance is how far the next waypoint of color to lies from one of color from, so a full cycle
// when both are the same.
func distance(from, to Color) int {
	return (int(to-from)+colorCount-1)%colorCount + 1
}

// Distance follows the program from a red waypoint and sums the distances traveled.
func Distance(program []Color) int {
	position := Color(0)
	total := 0
	for _, next := range program {
		total += distance(position, next)
		position = next
	}
	return total
}

// GreedyDistance rearranges the program so that each step uses the remaining color that moves
// the robot furthest, and sums the distances of that rearranged program.
func GreedyDistance(program []Color) int {
	var remaining [colorCount]int
	for _, color := range program {
		remaining[color]++
	}
	position := Color(0)
	total := 0
	for range program {
		// The same color is a full cycle away and each color before it one step less.
		for step := range colorCount {
			next := (position - Color(step) + colorCount) % colorCount
			if remaining[next] > 0 {
				remaining[next]--
				total += distance(position, next)
				position = next
				break
			}
		}
	}
	return total
}
