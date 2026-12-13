// Package safe finds the password of a safe by following the rotations of its dial.
package safe

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	dialSize      = 100
	startPosition = 50
)

// Rotation is a turn of the dial in clicks: positive to the right, negative to the left.
type Rotation int

func parseDistance(digits string) Rotation {
	// 31 bits keep every distance inside an int, whatever its size on the platform.
	distance, err := strconv.ParseUint(digits, 10, 31)
	if err != nil {
		panic(err)
	}
	return Rotation(distance)
}

func parseRotation(line string) Rotation {
	if digits, ok := strings.CutPrefix(line, "R"); ok {
		return parseDistance(digits)
	}
	if digits, ok := strings.CutPrefix(line, "L"); ok {
		return -parseDistance(digits)
	}
	panic(fmt.Sprintf("rotation %q starts with neither L nor R", line))
}

// ParseRotations reads a document with one rotation per line, such as "L7" or "R250".
func ParseRotations(document string) []Rotation {
	var rotations []Rotation
	for line := range strings.Lines(document) {
		rotations = append(rotations, parseRotation(strings.TrimRight(line, "\r\n")))
	}
	return rotations
}

// turn returns the position the dial stops at and how many clicks of the rotation point at zero.
func turn(position int, rotation Rotation) (stop int, zeroClicks int) {
	clicks := int(rotation)
	stop = ((position+clicks%dialSize)%dialSize + dialSize) % dialSize
	if clicks >= 0 {
		return stop, (position + clicks) / dialSize
	}
	// A turn to the left is a turn to the right on the mirrored dial.
	mirrored := (dialSize - position) % dialSize
	return stop, (mirrored - clicks) / dialSize
}

// Passwords holds what each password method makes of the same rotations.
type Passwords struct {
	// ZeroStops is how many rotations leave the dial pointing at zero.
	ZeroStops int
	// ZeroClicks is how many clicks point the dial at zero, at the end of a rotation or during it.
	ZeroClicks int
}

// FindPasswords follows the rotations from the start position of the dial.
func FindPasswords(rotations []Rotation) Passwords {
	var passwords Passwords
	position := startPosition
	for _, rotation := range rotations {
		stop, zeroClicks := turn(position, rotation)
		if stop == 0 {
			passwords.ZeroStops++
		}
		passwords.ZeroClicks += zeroClicks
		position = stop
	}
	return passwords
}
