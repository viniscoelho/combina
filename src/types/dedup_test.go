package types

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDedupIndex_ExactSameSizeDuplicate(t *testing.T) {
	r := require.New(t)

	existing := [][]int{{3, 1, 2}}
	di := newDedupIndex(existing, 3)

	r.True(di.isDuplicate([]int{1, 2, 3}), "identical same-size game must be rejected")
	r.False(di.isDuplicate([]int{1, 2, 4}), "different same-size game must be allowed")
}

func TestDedupIndex_SubsetOfLongerGame(t *testing.T) {
	r := require.New(t)

	// existing 4-number game; generating 3-number games
	existing := [][]int{{1, 2, 3, 4}}
	di := newDedupIndex(existing, 3)

	r.True(di.isDuplicate([]int{1, 2, 3}), "subset of a longer game must be rejected")
	r.True(di.isDuplicate([]int{2, 3, 4}), "subset of a longer game must be rejected")
	r.False(di.isDuplicate([]int{1, 2, 5}), "non-subset must be allowed")
}

func TestDedupIndex_ShorterExistingNeverBlocks(t *testing.T) {
	r := require.New(t)

	// existing game is smaller than the games being generated: a larger new
	// game can never be a subset of it, so it must never block.
	existing := [][]int{{1, 2}}
	di := newDedupIndex(existing, 3)

	r.False(di.isDuplicate([]int{1, 2, 3}))
	r.False(di.isDuplicate([]int{1, 2, 4}))
}

func TestDedupIndex_RecordBlocksFutureCandidate(t *testing.T) {
	r := require.New(t)

	di := newDedupIndex(nil, 3)
	r.False(di.isDuplicate([]int{1, 2, 3}))

	di.record([]int{1, 2, 3})
	r.True(di.isDuplicate([]int{1, 2, 3}), "recorded game must be rejected afterwards")
}

func TestDedupIndex_MixedExistingSizes(t *testing.T) {
	r := require.New(t)

	existing := [][]int{
		{1, 2, 3},    // same size -> exact
		{4, 5, 6, 7}, // longer -> subset source
		{9, 10},      // shorter -> ignored
	}
	di := newDedupIndex(existing, 3)

	r.True(di.isDuplicate([]int{1, 2, 3}), "exact same-size match")
	r.True(di.isDuplicate([]int{5, 6, 7}), "subset of longer game")
	r.False(di.isDuplicate([]int{4, 5, 8}), "not fully contained anywhere")
}

func TestGameKey_SubsetOf(t *testing.T) {
	r := require.New(t)

	set := newGameKey([]int{1, 2, 3, 4, 99})
	r.True(newGameKey([]int{1, 2, 3}).subsetOf(set))
	r.True(newGameKey([]int{4, 99}).subsetOf(set))
	r.False(newGameKey([]int{1, 5}).subsetOf(set))
	r.False(newGameKey([]int{0}).subsetOf(set))
	r.False(newGameKey([]int{98}).subsetOf(set))
}

func TestGameKey_IgnoresOrder(t *testing.T) {
	require.Equal(t, newGameKey([]int{3, 64, 1}), newGameKey([]int{1, 3, 64}))
}

func TestGames_FitInGameKey(t *testing.T) {
	for name, r := range Games {
		require.GreaterOrEqual(t, r.Min, 0, name)
		require.Less(t, r.Max, 128, name)
	}
}

// TestGenerator_NeverProducesSubsetOfExisting exercises the full generator path
// to ensure a generated game is never a subset of a longer existing game.
func TestGenerator_NeverProducesSubsetOfExisting(t *testing.T) {
	r := require.New(t)

	numGames := 50
	numEach := 15
	gameType := "Lotofacil"

	// One existing 16-number Lotofacil game. Any generated 15-number game that
	// is fully contained in it must be rejected.
	existing := [][]int{{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}}

	dto := newLottoInputDTO(numGames, numEach, []int{}, []int{}, gameType)
	input, err := NewLottoInput(dto)
	r.NoError(err)

	gen := mustNewGenerator(t, input, existing)
	lotto, err := gen.GenerateLottoCombination()
	r.NoError(err)

	super := newGameKey(existing[0])
	for _, game := range lotto.Numbers.Combination {
		r.False(newGameKey(game).subsetOf(super), "generated game must not be a subset of existing longer game: %+v", game)
	}
}

func TestGenerateLottoCombination_SeededSpaceExhausted(t *testing.T) {
	r := require.New(t)

	numGames, numEach, gameType := 2, 15, "Lotofacil"
	excluded := []int{1, 2, 3, 4, 5, 6, 7, 8}
	dto := LottoInputDTO{NumGames: &numGames, NumEachGame: &numEach, GameType: &gameType, ExcludedNumbers: excluded}
	input, err := NewLottoInput(dto)
	r.NoError(err)

	// Only numbers 9..25 are left, so this single 17-number game contains every
	// possible 15-number game and nothing new can ever be produced.
	existing := [][]int{{9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25}}

	_, err = mustNewGenerator(t, input, existing).GenerateLottoCombination()
	r.ErrorAs(err, &GenerationExhaustedError{})
}

func TestGenerateLottoCombination_FillsWholeSpace(t *testing.T) {
	r := require.New(t)

	// C(17,15) = 136: asking for every possible game must terminate and succeed.
	numGames, numEach, gameType := 136, 15, "Lotofacil"
	excluded := []int{1, 2, 3, 4, 5, 6, 7, 8}
	dto := LottoInputDTO{NumGames: &numGames, NumEachGame: &numEach, GameType: &gameType, ExcludedNumbers: excluded}
	input, err := NewLottoInput(dto)
	r.NoError(err)

	lotto, err := mustNewGenerator(t, input, nil).GenerateLottoCombination()
	r.NoError(err)
	r.Len(lotto.Numbers.Combination, numGames)
}

func TestGenerateLottoCombination_ReturnsPartialWhenSpaceRunsOut(t *testing.T) {
	r := require.New(t)

	// Numbers 9..25 allow C(17,15)=136 games. The seeded 16-number game holds
	// C(16,15)=16 of them, so only 120 can still be generated.
	numGames, numEach, gameType := 136, 15, "Lotofacil"
	excluded := []int{1, 2, 3, 4, 5, 6, 7, 8}
	input, err := NewLottoInput(LottoInputDTO{NumGames: &numGames, NumEachGame: &numEach, GameType: &gameType, ExcludedNumbers: excluded})
	r.NoError(err)

	existing := [][]int{{9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24}}
	lotto, err := mustNewGenerator(t, input, existing).GenerateLottoCombination()
	r.NoError(err)
	r.Len(lotto.Numbers.Combination, 120)
	r.Equal(120, lotto.Numbers.Rows)
}
