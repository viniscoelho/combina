package types

import (
	"fmt"
	"log"
	"testing"

	"combina/src/types/ds"
	"github.com/stretchr/testify/require"
)

type testCases struct {
	name       string
	numGames   int
	numEach    int
	fixed      []int
	favored []int
	gameType   string
	result     []int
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
		rgg := NewGameGenerator(input, nil)
		game, err := rgg.GenerateValidGame()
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

	rgg := NewGameGenerator(input, nil)
	lotto, err := rgg.GenerateLottoCombination()
	r.NoError(err)
	r.Equal(*dto.NumGames, lotto.Numbers.Rows)
	r.Equal(*dto.NumEachGame, lotto.Numbers.Columns)
	r.Equal(*dto.GameType, lotto.GameType)
	r.Equal(*dto.Alias, lotto.Alias)
}

func TestGenerateLottoCombination_Favored_PossibleEntries(t *testing.T) {
	r := require.New(t)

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
					name:       fmt.Sprintf("%v games -- %v fixed, %v favored", ng*numGames, f, ms),
					numGames:   ng * numGames,
					numEach:    numEach,
					fixed:      fixed,
					favored: favored,
					gameType:   gameType,
					result:     result,
				}

				s := ds.NewIntStackFromSlice(cur.result)
				i, j := 0, 0
				for !s.IsEmpty() && i < f {
					value, err := s.Pop()
					r.NoError(err)
					cur.fixed[i] = value
					i++
				}

				for !s.IsEmpty() && j < ms {
					value, err := s.Pop()
					r.NoError(err)
					cur.favored[j] = value
					j++
				}
				cases = append(cases, cur)
			}
		}
	}
	for _, tc := range cases {
		r := require.New(t)
		t.Run(tc.name, func(t *testing.T) {
			dto := newLottoInputDTO(tc.numGames, tc.numEach, tc.fixed, tc.favored, tc.gameType)
			input, err := NewLottoInput(dto)
			r.NoError(err)

			rgg := NewGameGenerator(input, nil)
			lotto, err := rgg.GenerateLottoCombination()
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

		lotto, err := NewGameGenerator(input, nil).GenerateLottoCombination()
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
		rgg := NewGameGenerator(input, nil)
		game, err := rgg.GenerateValidGame()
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

	rgg := NewGameGenerator(input, nil)
	lotto, err := rgg.GenerateLottoCombination()
	r.NoError(err)
	r.Equal(*dto.NumGames, lotto.Numbers.Rows)
	r.Equal(*dto.NumEachGame, lotto.Numbers.Columns)
	r.Equal(*dto.GameType, lotto.GameType)
	r.Equal(*dto.Alias, lotto.Alias)
}

func TestGenerateLottoCombination_PossibleEntries(t *testing.T) {
	r := require.New(t)

	cases := make([]testCases, 0)
	for f := 0; f <= 4; f++ {
		for ng := 1; ng <= 5; ng++ {
			numGames := 100
			numEach := 13
			fixed := []int{13, 41, 62, 78}
			gameType := "Quina-Brasil"
			result := []int{12, 25, 51, 60, 74}

			cur := testCases{
				name:       fmt.Sprintf("%v games -- %v fixed", ng*numGames, f),
				numGames:   ng * numGames,
				numEach:    numEach,
				fixed:      fixed,
				favored: []int{},
				gameType:   gameType,
				result:     result,
			}

			s := ds.NewIntStackFromSlice(cur.result)
			i := 0
			for !s.IsEmpty() && i < f {
				value, err := s.Pop()
				r.NoError(err)
				cur.fixed[i] = value
				i++
			}
			cases = append(cases, cur)
		}
	}
	for _, tc := range cases {
		r := require.New(t)
		t.Run(tc.name, func(t *testing.T) {
			dto := newLottoInputDTO(tc.numGames, tc.numEach, tc.fixed, tc.favored, tc.gameType)
			input, err := NewLottoInput(dto)
			r.NoError(err)

			rgg := NewGameGenerator(input, nil)
			lotto, err := rgg.GenerateLottoCombination()
			r.NoError(err)
			ans, err := evaluateCombination(lotto, tc.result)
			r.NoError(err)
			log.Printf("num_games: %v -- results: %+v", tc.numGames, ans)
		})
	}
}
