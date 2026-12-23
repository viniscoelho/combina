package types

import (
	"fmt"
	"log"
	"testing"

	"github.com/stretchr/testify/require"
)

type testCases struct {
	name     string
	numGames int
	numEach  int
	fixed    []int
	favored  []int
	gameType string
	result   []int
}

func TestGenerateValidGame_Favored_NoRepeatedNumbers(t *testing.T) {
	r := require.New(t)

	numGames := 100
	numEach := 13
	fixed := []int{13, 41, 60, 78}
	favored := []int{5, 7, 12, 21, 25, 32, 37, 39, 45, 51, 55, 56, 61, 64, 74, 80}
	gameType := "Quina-Brasil"
	dto := newLottoInputDTO(numGames, numEach, fixed, favored, gameType)
	input, err := NewLottoInput(dto)
	r.NoError(err)

	for i := 0; i < maxRepetitions; i++ {
		counter := make(map[int]bool)
		gen := mustNewGenerator(t, input, nil)
		game, err := gen.GenerateValidGame()
		r.NoError(err)

		for _, num := range game {
			if _, ok := counter[num]; ok {
				r.Failf("a game should not have repeated numbers", "got: %+v", game)
			}
			counter[num] = true
		}
	}
}

func TestGenerateLottoCombination_Favored(t *testing.T) {
	r := require.New(t)

	numGames := 100
	numEach := 13
	fixed := []int{13, 41, 60, 78}
	favored := []int{5, 7, 12, 21, 25, 32, 37, 39, 45, 51, 55, 56, 61, 64, 74, 80}
	gameType := "Quina-Brasil"
	dto := newLottoInputDTO(numGames, numEach, fixed, favored, gameType)
	input, err := NewLottoInput(dto)
	r.NoError(err)

	gen := mustNewGenerator(t, input, nil)
	lotto, err := gen.GenerateLottoCombination()
	r.NoError(err)
	r.Equal(*dto.NumGames, lotto.Numbers.Rows)
	r.Equal(*dto.NumEachGame, lotto.Numbers.Columns)
	r.Equal(*dto.GameType, lotto.GameType)
	r.Equal(*dto.Alias, lotto.Alias)
}

func TestGenerateLottoCombination_Favored_PossibleEntries(t *testing.T) {
	cases := make([]testCases, 0)
	for f := 0; f <= 4; f++ {
		for ms := 0; ms <= 5-f; ms++ {
			for ng := 1; ng <= 5; ng++ {
				numGames := 100
				numEach := 13
				fixed := []int{13, 41, 62, 78}
				favored := []int{5, 7, 14, 21, 29, 32, 37, 39, 45, 50, 55, 56, 61, 64, 71, 80}
				gameType := "Quina-Brasil"
				result := []int{12, 25, 51, 60, 74}

				cur := testCases{
					name:     fmt.Sprintf("%v games -- %v fixed, %v favored", ng*numGames, f, ms),
					numGames: ng * numGames,
					numEach:  numEach,
					fixed:    fixed,
					favored:  favored,
					gameType: gameType,
					result:   result,
				}

				// Move the drawn numbers, last first, into fixed and then favored.
				rest := cur.result
				for i := 0; i < f && len(rest) > 0; i++ {
					cur.fixed[i], rest = rest[len(rest)-1], rest[:len(rest)-1]
				}
				for j := 0; j < ms && len(rest) > 0; j++ {
					cur.favored[j], rest = rest[len(rest)-1], rest[:len(rest)-1]
				}
				cases = append(cases, cur)
			}
		}
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)
			dto := newLottoInputDTO(tc.numGames, tc.numEach, tc.fixed, tc.favored, tc.gameType)
			input, err := NewLottoInput(dto)
			r.NoError(err)

			gen := mustNewGenerator(t, input, nil)
			lotto, err := gen.GenerateLottoCombination()
			r.NoError(err)
			ans, err := evaluateCombination(lotto, tc.result)
			r.NoError(err)
			log.Printf("num_games: %v -- results: %+v", tc.numGames, ans)
		})
	}
}

func evaluateCombination(l Lotto, results []int) (map[int]int, error) {
	lookup := make(map[int]bool)
	for _, r := range results {
		lookup[r] = true
	}

	ans := make(map[int]int)
	for i := 0; i < l.Numbers.Rows; i++ {
		var count int
		for j := 0; j < l.Numbers.Columns; j++ {
			num := l.Numbers.Combination[i][j]
			if _, ok := lookup[num]; ok {
				count++
			}
		}
		if count > 2 {
			ans[count]++
		}
	}

	return ans, nil
}

func TestGenerateLottoCombination_ClassRatios(t *testing.T) {
	r := require.New(t)

	numGames, numEach, gameType := 300, 6, "Mega-Sena"
	favored := []int{1, 2, 3}
	disfavored := []int{4, 5, 6}

	for run := 0; run < 10; run++ {
		input, err := NewLottoInput(LottoInputDTO{NumGames: &numGames, NumEachGame: &numEach, GameType: &gameType, FavoredNumbers: favored, DisfavoredNumbers: disfavored})
		r.NoError(err)

		lotto, err := mustNewGenerator(t, input, nil).GenerateLottoCombination()
		r.NoError(err)

		count := make(map[int]int)
		for _, game := range lotto.Numbers.Combination {
			for _, n := range game {
				count[n]++
			}
		}

		avg := func(nums []int) float64 {
			total := 0
			for _, n := range nums {
				total += count[n]
			}
			return float64(total) / float64(len(nums))
		}
		neutral := make([]int, 0)
		for n := 7; n <= Games[gameType].Max; n++ {
			neutral = append(neutral, n)
		}

		favoredRatio := avg(favored) / avg(neutral)
		disfavoredRatio := avg(disfavored) / avg(neutral)
		r.InDelta(1.75, favoredRatio, 0.2, "favored/neutral ratio")
		r.InDelta(0.5, disfavoredRatio, 0.1, "disfavored/neutral ratio")
	}
}
func TestGenerateValidGame_NoRepeatedNumbers(t *testing.T) {
	r := require.New(t)

	numGames := 100
	numEach := 13
	fixed := []int{13, 41, 60, 78}
	var favored []int
	gameType := "Quina-Brasil"
	dto := newLottoInputDTO(numGames, numEach, fixed, favored, gameType)
	input, err := NewLottoInput(dto)
	r.NoError(err)

	for i := 0; i < maxRepetitions; i++ {
		counter := make(map[int]bool)
		gen := mustNewGenerator(t, input, nil)
		game, err := gen.GenerateValidGame()
		r.NoError(err)

		for _, num := range game {
			if _, ok := counter[num]; ok {
				r.Failf("a game should not have repeated numbers", "got: %+v", game)
			}
			counter[num] = true
		}
	}
}

func TestGenerateLottoCombination(t *testing.T) {
	r := require.New(t)

	numGames := 100
	numEach := 13
	fixed := []int{13, 41, 60, 78}
	var favored []int
	gameType := "Quina-Brasil"
	dto := newLottoInputDTO(numGames, numEach, fixed, favored, gameType)
	input, err := NewLottoInput(dto)
	r.NoError(err)

	gen := mustNewGenerator(t, input, nil)
	lotto, err := gen.GenerateLottoCombination()
	r.NoError(err)
	r.Equal(*dto.NumGames, lotto.Numbers.Rows)
	r.Equal(*dto.NumEachGame, lotto.Numbers.Columns)
	r.Equal(*dto.GameType, lotto.GameType)
	r.Equal(*dto.Alias, lotto.Alias)
}

func TestGenerateLottoCombination_PossibleEntries(t *testing.T) {
	cases := make([]testCases, 0)
	for f := 0; f <= 4; f++ {
		for ng := 1; ng <= 5; ng++ {
			numGames := 100
			numEach := 13
			fixed := []int{13, 41, 62, 78}
			gameType := "Quina-Brasil"
			result := []int{12, 25, 51, 60, 74}

			cur := testCases{
				name:     fmt.Sprintf("%v games -- %v fixed", ng*numGames, f),
				numGames: ng * numGames,
				numEach:  numEach,
				fixed:    fixed,
				favored:  []int{},
				gameType: gameType,
				result:   result,
			}

			// Move the drawn numbers, last first, into fixed.
			rest := cur.result
			for i := 0; i < f && len(rest) > 0; i++ {
				cur.fixed[i], rest = rest[len(rest)-1], rest[:len(rest)-1]
			}
			cases = append(cases, cur)
		}
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)
			dto := newLottoInputDTO(tc.numGames, tc.numEach, tc.fixed, tc.favored, tc.gameType)
			input, err := NewLottoInput(dto)
			r.NoError(err)

			gen := mustNewGenerator(t, input, nil)
			lotto, err := gen.GenerateLottoCombination()
			r.NoError(err)
			ans, err := evaluateCombination(lotto, tc.result)
			r.NoError(err)
			log.Printf("num_games: %v -- results: %+v", tc.numGames, ans)
		})
	}
}

func countPicks(games [][]int) map[int]int {
	count := make(map[int]int)
	for _, game := range games {
		for _, n := range game {
			count[n]++
		}
	}
	return count
}

func TestGenerateLottoCombination_BalancedDistribution(t *testing.T) {
	cases := []LottoInput{
		{NumGames: 1000, NumEachGame: 6, GameType: "Mega-Sena"},
		{NumGames: 500, NumEachGame: 13, FixedNumbers: []int{1, 2, 3}, ExcludedNumbers: []int{4, 5}, GameType: "Quina-Brasil"},
		{NumGames: 2000, NumEachGame: 15, GameType: "Lotofacil"},
		{NumGames: 7, NumEachGame: 6, GameType: "Mega-Sena"},
	}
	for _, in := range cases {
		t.Run(fmt.Sprintf("%s %d games", in.GameType, in.NumGames), func(t *testing.T) {
			r := require.New(t)
			skip := make(map[int]bool)
			for _, n := range append(append([]int{}, in.FixedNumbers...), in.ExcludedNumbers...) {
				skip[n] = true
			}
			for run := 0; run < 20; run++ {
				lotto, err := mustNewGenerator(t, in, nil).GenerateLottoCombination()
				r.NoError(err)
				r.Equal(in.NumGames, lotto.Numbers.Rows)

				count := countPicks(lotto.Numbers.Combination)
				lo, hi := in.NumGames, 0
				for n := Games[in.GameType].Min; n <= Games[in.GameType].Max; n++ {
					if skip[n] {
						continue
					}
					if count[n] < lo {
						lo = count[n]
					}
					if count[n] > hi {
						hi = count[n]
					}
				}
				r.LessOrEqual(hi-lo, 15, "neutral numbers should be picked about equally often")
			}
		})
	}
}

func TestGenerateLottoCombination_ClassRatios_ManyDisfavored(t *testing.T) {
	r := require.New(t)

	favored := seq(1, 10)
	disfavored := seq(11, 50)
	neutral := seq(51, 60)
	in := LottoInput{NumGames: 2000, NumEachGame: 6, FavoredNumbers: favored, DisfavoredNumbers: disfavored, GameType: "Mega-Sena"}

	for run := 0; run < 5; run++ {
		lotto, err := mustNewGenerator(t, in, nil).GenerateLottoCombination()
		r.NoError(err)

		count := countPicks(lotto.Numbers.Combination)
		avg := func(nums []int) float64 {
			total := 0
			for _, n := range nums {
				total += count[n]
			}
			return float64(total) / float64(len(nums))
		}
		r.InDelta(1.75, avg(favored)/avg(neutral), 0.15, "favored/neutral ratio")
		r.InDelta(0.5, avg(disfavored)/avg(neutral), 0.05, "disfavored/neutral ratio")
	}
}

func TestGenerateLottoCombination_FillsWholeSpaceWithFixed(t *testing.T) {
	r := require.New(t)

	// 12 fixed numbers leave C(13,3) = 286 distinct Lotofacil games.
	in := LottoInput{NumGames: 286, NumEachGame: 15, FixedNumbers: seq(1, 12), GameType: "Lotofacil"}
	for run := 0; run < 20; run++ {
		lotto, err := mustNewGenerator(t, in, nil).GenerateLottoCombination()
		r.NoError(err)
		r.Equal(286, lotto.Numbers.Rows)
	}
}

func TestGenerateLottoCombination_FillsSpaceLeftBySeed(t *testing.T) {
	r := require.New(t)

	// Of the 286 games, the 16-number seeds block every game containing 13
	// (C(12,2) = 66) and the exact seed blocks one more, leaving 219.
	seed := [][]int{
		append(seq(1, 12), 16, 17, 18),
	}
	for i := 14; i <= 25; i++ {
		for j := i + 1; j <= 25; j++ {
			seed = append(seed, append(seq(1, 13), i, j))
		}
	}
	in := LottoInput{NumGames: 286, NumEachGame: 15, FixedNumbers: seq(1, 12), GameType: "Lotofacil"}
	for run := 0; run < 5; run++ {
		lotto, err := mustNewGenerator(t, in, seed).GenerateLottoCombination()
		r.NoError(err)
		r.Equal(219, lotto.Numbers.Rows)
	}
}

func TestNewGameGenerator_RejectsInvalidInput(t *testing.T) {
	cases := map[string]struct {
		input    LottoInput
		existing [][]int
	}{
		"unknown game type":         {LottoInput{NumGames: 1, NumEachGame: 6, GameType: "Nope"}, nil},
		"invalid amount per game":   {LottoInput{NumGames: 1, NumEachGame: 7, GameType: "Lotomania"}, nil},
		"fixed number out of range": {LottoInput{NumGames: 1, NumEachGame: 6, FixedNumbers: []int{61}, GameType: "Mega-Sena"}, nil},
		"too few numbers left":      {LottoInput{NumGames: 1, NumEachGame: 15, ExcludedNumbers: seq(1, 11), GameType: "Lotofacil"}, nil},
		"seeded number out of range": {
			LottoInput{NumGames: 1, NumEachGame: 6, GameType: "Mega-Sena"},
			[][]int{{1, 2, 3, 4, 5, 200}},
		},
		"seeded number repeated": {
			LottoInput{NumGames: 1, NumEachGame: 6, GameType: "Mega-Sena"},
			[][]int{{1, 2, 3, 4, 5, 5}},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := NewGameGenerator(tc.input, tc.existing)
			require.ErrorAs(t, err, &InvalidDTOError{})
		})
	}
}

func TestGenerateLottoCombination_SameSeedSameGames(t *testing.T) {
	r := require.New(t)

	in := LottoInput{NumGames: 50, NumEachGame: 6, FavoredNumbers: seq(1, 5), DisfavoredNumbers: seq(6, 10), GameType: "Mega-Sena"}
	generate := func() [][]int {
		g := mustNewGenerator(t, in, nil)
		g.rng = testRand()
		lotto, err := g.GenerateLottoCombination()
		r.NoError(err)
		return lotto.Numbers.Combination
	}
	r.Equal(generate(), generate())
}
