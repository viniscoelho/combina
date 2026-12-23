package types

import (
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
	// A map to count how many times a number has been used (decremented each pick)
	repeated map[int]int
	// Per-number class factor: favored=1.75, disfavored=0.5, neutral=1.0
	classFactor map[int]float64
	// Counts how many times each number has been picked across all generated games
	picked map[int]int
	// A slice having the fixed numbers
	fixedNumbers []int
	// Number of games (a.k.a. combinations) to be generated
	numGames int
	// Amount of numbers for each game
	numEachGame int
	// Maximum value allowed for each non-fixed number to be used
	maxUsage int
	// Game set kind, e.g., Quina, Lotofacil, ...
	gameType string
	// An alias for the game set
	alias string
}

// NewGameGenerator creates a generator with adaptive inverse-frequency
// selection: numbers picked less often so far are preferred, so the full set
// converges toward an even distribution. Favored numbers are biased to appear
// 1.75× as often as neutral ones and disfavored numbers 0.5×; with neither set
// every number is neutral and the distribution is simply balanced.
//
// existing pre-seeds the duplicate-check map so that games already known
// (e.g. imported from a file) are never re-generated.
func NewGameGenerator(input LottoInput, existing [][]int) *gameGenerator {
	g := gameGenerator{
		repeated:     make(map[int]int),
		classFactor:  make(map[int]float64),
		picked:       make(map[int]int),
		fixedNumbers: make([]int, len(input.FixedNumbers)),
		numGames:     input.NumGames,
		numEachGame:  input.NumEachGame,
		gameType:     input.GameType,
		alias:        input.Alias,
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
	for num := gameRange.Min; num <= gameRange.Max; num++ {
		if skip[num] {
			continue
		}
		if f, ok := factor[num]; ok {
			g.classFactor[num] = f
		} else {
			g.classFactor[num] = neutralFactor
		}
	}

	// maxUsage is the ceiling of (non-fixed slots needed across all games)
	// divided by (non-fixed, non-excluded numbers available), plus one.
	// poolSize is 0 only when fixed+excluded cover the whole range, which
	// validation allows solely when every slot is fixed (need == 0).
	slots := (g.numEachGame - len(g.fixedNumbers)) * g.numGames
	if poolSize := len(g.classFactor); poolSize > 0 {
		g.maxUsage = slots/poolSize + 1
		if slots%poolSize != 0 {
			g.maxUsage++
		}
	}

	g.initialize()

	g.dedup = newDedupIndex(existing, g.numEachGame)

	return &g
}

// initialize (re-)fills the usage budget of every eligible number: maxUsage
// plus a margin of 2 so numbers are not exhausted before the last games can be
// assembled, scaled by the number's class factor.
//
// picked is deliberately kept: weights compare pick counts normalized by
// classFactor, so carrying them over keeps both the balance among neutral
// numbers and the favored/disfavored ratios intact across budget resets.
//
// Called once at construction and again if the pool is exhausted mid-generation.
func (g *gameGenerator) initialize() {
	budget := float64(g.maxUsage + 2)
	for num, f := range g.classFactor {
		g.repeated[num] = int(budget * f)
	}
}

// GenerateCombination builds a candidate game using adaptive inverse-frequency
// weighting combined with per-class bias factors.
//
// Pick counts are first normalized by the class factor, so a favored number
// that has been picked 1.75 times as often as a neutral one counts as equally
// used. For each eligible number n (not fixed, not excluded, budget > 0):
//
//	norm(n) = picked[n] / classFactor[n]
//	weight  = int((maxNorm - norm(n) + 1) × classFactor[n] × 100)
//
// where maxNorm is the highest normalized count among eligible numbers this
// call, and classFactor is 1.75 for favored, 0.5 for disfavored, 1.0 for
// neutral.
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
// meaningful precision for the roulette-wheel sampler in weightedSample.
//
// Returns nil if fewer eligible numbers remain than needed to fill a game.
func (g *gameGenerator) GenerateCombination() []int {
	need := g.numEachGame - len(g.fixedNumbers)

	candidates := make([]int, 0)
	for num, budget := range g.repeated {
		if budget > 0 {
			candidates = append(candidates, num)
		}
	}

	if len(candidates) < need {
		return nil
	}

	norm := func(n int) float64 {
		return float64(g.picked[n]) / g.classFactor[n]
	}

	maxNorm := 0.0
	for _, n := range candidates {
		if v := norm(n); v > maxNorm {
			maxNorm = v
		}
	}

	weight := func(n int) int {
		return int((maxNorm - norm(n) + 1) * g.classFactor[n] * 100)
	}

	return weightedSample(candidates, weight, need)
}

// GenerateValidGame produces one unique game by repeatedly calling
// GenerateCombination until a combination is found that has not been
// generated before. It then appends fixed numbers, sorts, records the game in
// the duplicate-check map, and decrements usage counters for non-fixed numbers.
//
// If GenerateCombination returns nil (pool exhausted), initialize() resets the
// usage budgets before retrying.
//
// Duplicate rejections never touch the budgets, so when every unseen game
// needs a number whose budget is spent the loop would spin forever; budgets
// are therefore also reset every budgetResetInterval consecutive rejections.
// After maxGenerationAttempts rejections it gives up with
// GenerationExhaustedError — the remaining space is empty or too sparse.
func (g *gameGenerator) GenerateValidGame() ([]int, error) {
	fixed := make(map[int]bool, len(g.fixedNumbers))
	for _, num := range g.fixedNumbers {
		fixed[num] = true
	}

	for attempt := 1; attempt <= maxGenerationAttempts; attempt++ {
		numbers := g.GenerateCombination()
		if numbers == nil {
			g.initialize()
			continue
		}

		// add the fixed numbers to the result
		for _, num := range g.fixedNumbers {
			numbers = append(numbers, num)
		}
		sort.Slice(numbers, func(i, j int) bool {
			return numbers[i] < numbers[j]
		})

		if g.dedup.isDuplicate(numbers) {
			if attempt%budgetResetInterval == 0 {
				g.initialize()
			}
			continue
		}
		g.dedup.record(numbers)

		// Decrement usage counters and increment picked only for non-fixed numbers.
		for _, num := range numbers {
			if !fixed[num] {
				g.repeated[num]--
				g.picked[num]++
			}
		}
		return numbers, nil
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
