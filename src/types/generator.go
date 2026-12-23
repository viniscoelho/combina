package types

import (
	"math/rand"
	"sort"
	"time"

	"github.com/google/uuid"
)

const (
	favoredFactor    = 1.75
	disfavoredFactor = 0.5
	neutralFactor    = 1.0
)

type gameGenerator struct {
	// Rejects games that duplicate or are subsets of already-seen games
	dedup *dedupIndex
	// Numbers that may be drawn: in range, neither fixed nor excluded
	pool []int
	// Per-number class factor, indexed by number: favored=1.75,
	// disfavored=0.5, neutral=1.0
	classFactor []float64
	// How many times each number has been picked so far, indexed by number
	picked []int
	// A slice having the fixed numbers
	fixedNumbers []int
	// Number of games (a.k.a. combinations) to be generated
	numGames int
	// Amount of numbers for each game
	numEachGame int
	// Game set kind, e.g., Quina, Lotofacil, ...
	gameType string
	// An alias for the game set
	alias string
	// Source of randomness; tests swap it for a seeded one to get repeatable games
	rng *rand.Rand
}

// NewGameGenerator creates a generator with adaptive inverse-frequency
// selection: numbers picked less often so far are preferred, so the full set
// converges toward an even distribution. Favored numbers are biased to appear
// 1.75× as often as neutral ones and disfavored numbers 0.5×; with neither set
// every number is neutral and the distribution is simply balanced.
//
// existing pre-seeds the duplicate-check map so that games already known
// (e.g. imported from a file) are never re-generated.
//
// The input and every seeded game are validated, so a generator can always
// fill a game; InvalidDTOError is returned otherwise.
func NewGameGenerator(input LottoInput, existing [][]int) (*gameGenerator, error) {
	if err := validateInput(input); err != nil {
		return nil, err
	}
	for _, game := range existing {
		if !IsValidGame(input.GameType, game) {
			return nil, InvalidDTOError{Message: "seeded games contain invalid games"}
		}
	}

	g := gameGenerator{
		fixedNumbers: make([]int, len(input.FixedNumbers)),
		numGames:     input.NumGames,
		numEachGame:  input.NumEachGame,
		gameType:     input.GameType,
		alias:        input.Alias,
		rng:          rand.New(rand.NewSource(time.Now().UnixNano())),
	}
	copy(g.fixedNumbers, input.FixedNumbers)

	skip := make(map[int]bool, len(input.FixedNumbers)+len(input.ExcludedNumbers))
	for _, num := range input.FixedNumbers {
		skip[num] = true
	}
	for _, num := range input.ExcludedNumbers {
		skip[num] = true
	}
	factor := make(map[int]float64, len(input.FavoredNumbers)+len(input.DisfavoredNumbers))
	for _, num := range input.FavoredNumbers {
		factor[num] = favoredFactor
	}
	for _, num := range input.DisfavoredNumbers {
		factor[num] = disfavoredFactor
	}

	gameRange := Games[input.GameType]
	g.classFactor = make([]float64, gameRange.Max+1)
	g.picked = make([]int, gameRange.Max+1)
	for num := gameRange.Min; num <= gameRange.Max; num++ {
		if skip[num] {
			continue
		}
		g.pool = append(g.pool, num)
		if f, ok := factor[num]; ok {
			g.classFactor[num] = f
		} else {
			g.classFactor[num] = neutralFactor
		}
	}

	g.dedup = newDedupIndex(existing, g.numEachGame)

	return &g, nil
}

// GenerateCombination builds a candidate game using adaptive inverse-frequency
// weighting combined with per-class bias factors.
//
// Pick counts are first normalized by the class factor, so a favored number
// that has been picked 1.75 times as often as a neutral one counts as equally
// used. For each number n in the pool (not fixed, not excluded):
//
//	norm(n) = picked[n] / classFactor[n]
//	weight  = int((maxNorm - norm(n) + 1) × classFactor[n] × 100)
//
// where maxNorm is the highest normalized count in the pool, and classFactor
// is 1.75 for favored, 0.5 for disfavored, 1.0 for neutral.
//
// The adaptive term steers picks toward numbers that lag behind their target
// share, and because the target share is proportional to classFactor the
// counts converge to favored ≈ 1.75× and disfavored ≈ 0.5× the neutral count
// (favored is capped below 1.75× when games cover most of the range, e.g.
// Lotofácil, since a number cannot appear more than once per game). Without
// the normalization the adaptive term cancels the bias: favored numbers would
// only stay a constant number of picks ahead and their ratio would decay to 1.
//
// The ×100 scaling converts the float weight to an integer without losing
// meaningful precision for the roulette-wheel sampler in weightedSample. The
// smallest weight is 50 (a disfavored number at maxNorm); the floor of 1 only
// guards the sampler, which needs positive weights, against future factors.
func (g *gameGenerator) GenerateCombination() []int {
	need := g.numEachGame - len(g.fixedNumbers)

	norms := make([]float64, len(g.pool))
	maxNorm := 0.0
	for i, n := range g.pool {
		norms[i] = float64(g.picked[n]) / g.classFactor[n]
		if norms[i] > maxNorm {
			maxNorm = norms[i]
		}
	}

	weights := make([]int, len(g.pool))
	for i, n := range g.pool {
		weights[i] = max(1, int((maxNorm-norms[i]+1)*g.classFactor[n]*100))
	}

	return weightedSample(g.rng, g.pool, weights, need)
}

// GenerateValidGame produces one unique game by repeatedly calling
// GenerateCombination until a combination is found that has not been
// generated before. It then appends fixed numbers, sorts, records the game in
// the duplicate-check map, and increments the pick counters of non-fixed
// numbers.
//
// Duplicate rejections leave the pick counters untouched, so every retry is an
// independent draw from the same distribution. After maxGenerationAttempts
// rejections it gives up with GenerationExhaustedError — the remaining space
// is empty or too sparse.
func (g *gameGenerator) GenerateValidGame() ([]int, error) {
	for attempt := 1; attempt <= maxGenerationAttempts; attempt++ {
		numbers := g.GenerateCombination()
		candidate := append(numbers, g.fixedNumbers...)
		sort.Ints(candidate)

		if g.dedup.isDuplicate(candidate) {
			continue
		}
		g.dedup.record(candidate)

		for _, num := range numbers {
			g.picked[num]++
		}
		return candidate, nil
	}

	return nil, GenerationExhaustedError{}
}

// GenerateLottoCombination generates up to numGames combinations and packages
// them into a Lotto value with a new UUID and the current timestamp.
//
// When no further distinct game can be found the games produced so far are
// returned, so the result may hold fewer than numGames rows; callers compare
// Rows with the requested amount. GenerationExhaustedError is returned only
// when not a single game could be produced.
func (g *gameGenerator) GenerateLottoCombination() (Lotto, error) {
	combination := make([][]int, 0, g.numGames)
	for i := 0; i < g.numGames; i++ {
		numbers, err := g.GenerateValidGame()
		if err != nil {
			if len(combination) == 0 {
				return Lotto{}, err
			}
			break
		}
		combination = append(combination, numbers)
	}

	id := uuid.New()
	gc := GameCombo{
		Combination: combination,
		Rows:        len(combination),
		Columns:     g.numEachGame,
	}

	return Lotto{
		ID:        id.String(),
		Numbers:   gc,
		GameType:  g.gameType,
		CreatedOn: time.Now(),
		Alias:     g.alias,
	}, nil
}
