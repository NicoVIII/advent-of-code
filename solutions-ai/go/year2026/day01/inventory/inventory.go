// Package inventory identifies types of things by how many containers hold them.
package inventory

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

const (
	// groupSize is how many IDs are multiplied together.
	groupSize = 3
	// idBits keeps the product of a group inside a uint64.
	idBits = 64 / groupSize
)

// ID is the number of the type of thing a container holds.
type ID uint64

// ParseIDs reads a list with the ID of one container per line.
func ParseIDs(list string) ([]ID, error) {
	var ids []ID
	number := 0
	for line := range strings.Lines(list) {
		number++
		id, err := strconv.ParseUint(strings.TrimRight(line, "\r\n"), 10, idBits)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", number, err)
		}
		ids = append(ids, ID(id))
	}
	return ids, nil
}

func countIDs(ids []ID) map[ID]int {
	counts := map[ID]int{}
	for _, id := range ids {
		counts[id]++
	}
	return counts
}

// multiplyFirst multiplies the first IDs of a ranking by count. It fails if a tie leaves open which
// IDs those are.
func multiplyFirst(ranking []ID, counts map[ID]int) (uint64, error) {
	if len(ranking) < groupSize {
		return 0, fmt.Errorf("expected at least %d different IDs, got %d", groupSize, len(ranking))
	}
	if len(ranking) > groupSize {
		last, next := ranking[groupSize-1], ranking[groupSize]
		if counts[last] == counts[next] {
			return 0, fmt.Errorf("IDs %d and %d tie for the last place with a count of %d", last, next, counts[last])
		}
	}
	product := uint64(1)
	for _, id := range ranking[:groupSize] {
		product *= uint64(id)
	}
	return product, nil
}

// Products holds the multiplied IDs from both ends of the ranking.
type Products struct {
	// MostCommon is the product of the three IDs which appear most often.
	MostCommon uint64
	// LeastCommon is the product of the three IDs which appear least often.
	LeastCommon uint64
}

// FindProducts ranks the IDs by how often they appear and multiplies those at both ends.
func FindProducts(ids []ID) (Products, error) {
	counts := countIDs(ids)
	ranking := slices.SortedFunc(maps.Keys(counts), func(a, b ID) int {
		// The ID as second criterion only makes the error for a tie reproducible.
		return cmp.Or(cmp.Compare(counts[a], counts[b]), cmp.Compare(a, b))
	})

	leastCommon, err := multiplyFirst(ranking, counts)
	if err != nil {
		return Products{}, fmt.Errorf("least common IDs: %w", err)
	}
	slices.Reverse(ranking)
	mostCommon, err := multiplyFirst(ranking, counts)
	if err != nil {
		return Products{}, fmt.Errorf("most common IDs: %w", err)
	}
	return Products{MostCommon: mostCommon, LeastCommon: leastCommon}, nil
}
