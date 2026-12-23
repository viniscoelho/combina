package types

// gameKey is a game encoded as a bitmask: bit n is set when number n is in the
// game. Every game range lies within [0, 127] (see TestGames_FitInGameKey), so
// two words are enough. The encoding ignores order, which makes it usable both
// as a map key for exact matches and for subset tests with plain bit ops.
type gameKey [2]uint64

func newGameKey(nums []int) gameKey {
	var k gameKey
	for _, n := range nums {
		k[n/64] |= 1 << (n % 64)
	}
	return k
}

// subsetOf reports whether every number in k is also in other.
func (k gameKey) subsetOf(other gameKey) bool {
	return k[0]&^other[0] == 0 && k[1]&^other[1] == 0
}

// dedupIndex rejects a newly generated game when it duplicates or is fully
// contained in a previously seen game. It is shared by every generator.
//
// Two checks run, cheapest first:
//
//   - exact match against games of the SAME size, via a map lookup (O(1));
//   - subset match against games that are STRICTLY LONGER than the game being
//     generated (a shorter existing game can never contain the new one).
//
// Games must not contain repeated numbers, since the bitmask would collapse
// them; generated games never do and NewGameGenerator validates seeded ones.
type dedupIndex struct {
	generated   map[gameKey]bool
	supersets   []gameKey
	numEachGame int
}

// newDedupIndex seeds the index from the existing games. Games equal in length
// to numEachGame are stored for exact-match rejection; games longer than
// numEachGame are stored for subset rejection. Shorter games are ignored
// because a new game can never be a subset of a smaller set.
func newDedupIndex(existing [][]int, numEachGame int) *dedupIndex {
	di := &dedupIndex{
		generated:   make(map[gameKey]bool),
		numEachGame: numEachGame,
	}

	for _, game := range existing {
		switch {
		case len(game) == numEachGame:
			di.generated[newGameKey(game)] = true
		case len(game) > numEachGame:
			di.supersets = append(di.supersets, newGameKey(game))
		}
	}

	return di
}

// isDuplicate reports whether game is either an exact duplicate of a
// same-size game or a subset of a longer game.
func (di *dedupIndex) isDuplicate(game []int) bool {
	k := newGameKey(game)
	if di.generated[k] {
		return true
	}
	for _, super := range di.supersets {
		if k.subsetOf(super) {
			return true
		}
	}
	return false
}

// record marks game as generated so future candidates are rejected against it.
func (di *dedupIndex) record(game []int) {
	di.generated[newGameKey(game)] = true
}
