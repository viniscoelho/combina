package types

import (
	"fmt"
	"log"
	"testing"

	"combina/src/types/ds"
	"github.com/stretchr/testify/require"
)

func TestGenerateValidGame_RG_NoRepeatedNumbers(t *testing.T) {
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
		rgg := NewRandomGameGenerator(input, nil)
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

func TestGenerateLottoCombination_RG(t *testing.T) {
	r := require.New(t)

	numGames := 100
	numEach := 13
	fixed := []int{13, 41, 60, 78}
	favored := []int{5, 7, 12, 21, 25, 32, 37, 39, 45, 51, 55, 56, 61, 64, 74, 80}
	gameType := "Quina-Brasil"
	dto := newLottoInputDTO(numGames, numEach, fixed, favored, gameType)
	input, err := NewLottoInput(dto)
	r.NoError(err)

	rgg := NewRandomGameGenerator(input, nil)
	lotto, err := rgg.GenerateLottoCombination()
	r.NoError(err)
	r.Equal(*dto.NumGames, lotto.Numbers.Rows)
	r.Equal(*dto.NumEachGame, lotto.Numbers.Columns)
	r.Equal(*dto.GameType, lotto.GameType)
	r.Equal(*dto.Alias, lotto.Alias)
}

func TestGenerateLottoCombination_RG_PossibleEntries(t *testing.T) {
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

			rgg := NewRandomGameGenerator(input, nil)
			lotto, err := rgg.GenerateLottoCombination()
			r.NoError(err)
			ans, err := evaluateCombination(lotto, tc.result)
			r.NoError(err)
			log.Printf("num_games: %v -- results: %+v", tc.numGames, ans)
		})
	}
}
