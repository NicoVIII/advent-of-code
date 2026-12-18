// Package inventory finds the container IDs that appear most and least often in a list.
package inventory

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type ID int

// Parse reads one ID per line and panics on anything else.
func Parse(input string) []ID {
	lines := strings.Fields(input)
	ids := make([]ID, len(lines))
	for i, line := range lines {
		n, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		ids[i] = ID(n)
	}
	return ids
}

type idCount struct {
	id    ID
	count int
}

// byFrequency lists every distinct ID once, the most common first.
func byFrequency(ids []ID) []idCount {
	counts := map[ID]int{}
	for _, id := range ids {
		counts[id]++
	}
	ranked := make([]idCount, 0, len(counts))
	for id, count := range counts {
		ranked = append(ranked, idCount{id, count})
	}
	slices.SortFunc(ranked, func(a, b idCount) int { return cmp.Compare(b.count, a.count) })
	return ranked
}

// productOfFirstThree panics when a tie with the fourth leaves the three unclear, since the puzzle
// promises they are.
func productOfFirstThree(ranked []idCount) int {
	if len(ranked) < 3 {
		panic(fmt.Sprintf("need at least three distinct IDs, got %d", len(ranked)))
	}
	if len(ranked) > 3 && ranked[2].count == ranked[3].count {
		panic(fmt.Sprintf("IDs %d and %d tie for third place", ranked[2].id, ranked[3].id))
	}
	product := 1
	for _, entry := range ranked[:3] {
		product *= int(entry.id)
	}
	return product
}

// MostCommonProduct multiplies the three IDs that appear most often.
func MostCommonProduct(ids []ID) int {
	return productOfFirstThree(byFrequency(ids))
}

// LeastCommonProduct multiplies the three IDs that appear least often.
func LeastCommonProduct(ids []ID) int {
	ranked := byFrequency(ids)
	slices.Reverse(ranked)
	return productOfFirstThree(ranked)
}
