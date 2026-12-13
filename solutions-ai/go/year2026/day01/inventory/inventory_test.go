package inventory

import (
	"math/rand/v2"
	"slices"
	"testing"
	"testing/quick"
)

// shuffledContainers lists the first ID once, the second one twice and so on, in random order.
func shuffledContainers(idsByCount []ID, random *rand.Rand) []ID {
	var containers []ID
	for index, id := range idsByCount {
		containers = append(containers, slices.Repeat([]ID{id}, index+1)...)
	}
	random.Shuffle(len(containers), func(i, j int) {
		containers[i], containers[j] = containers[j], containers[i]
	})
	return containers
}

func TestFindProductsMultipliesBothEndsOfTheRanking(t *testing.T) {
	matches := func(seed uint64) bool {
		// Arrange
		random := rand.New(rand.NewPCG(seed, 0))
		var idsByCount []ID
		for _, index := range random.Perm(100)[:groupSize+random.IntN(20)] {
			idsByCount = append(idsByCount, ID(index+1))
		}
		least, most := idsByCount[:3], idsByCount[len(idsByCount)-3:]
		want := Products{
			MostCommon:  uint64(most[0] * most[1] * most[2]),
			LeastCommon: uint64(least[0] * least[1] * least[2]),
		}

		// Act
		got := FindProducts(shuffledContainers(idsByCount, random))

		// Assert
		return got == want
	}

	if err := quick.Check(matches, &quick.Config{MaxCount: 1000}); err != nil {
		t.Error(err)
	}
}
