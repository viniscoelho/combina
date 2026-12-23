package types

import "math/rand"

// weightedSample draws `need` distinct numbers from candidates without
// replacement. weights[i] is the integer weight of candidates[i]; at each step
// a candidate's selection probability is proportional to its weight.
//
// Algorithm: roulette-wheel selection. Draw a uniform random value in
// [0, total), then walk the pool subtracting weights until the running sum
// goes negative — the number that tipped it over is selected, swapped out of
// the pool and its weight taken off the total. Repeating `need` times costs
// O(n × need) where n = len(candidates), which stays small because n ≤ 100
// (Lotomania) and need ≤ 50.
//
// Assumes len(candidates) >= need and all weights > 0.
func weightedSample(rng *rand.Rand, candidates []int, weights []int, need int) []int {
	pool := make([]int, len(candidates))
	copy(pool, candidates)
	w := make([]int, len(weights))
	copy(w, weights)
	result := make([]int, 0, need)

	total := 0
	for _, x := range w {
		total += x
	}

	for len(result) < need {
		r := rng.Intn(total)
		for i := range pool {
			r -= w[i]
			if r < 0 {
				result = append(result, pool[i])
				total -= w[i]
				last := len(pool) - 1
				pool[i], w[i] = pool[last], w[last]
				pool, w = pool[:last], w[:last]
				break
			}
		}
	}

	return result
}
