package types

import "fmt"

// IsNumEachValid validates if the amount of picked numbers
// is valid according to the official lottery rules
func IsNumEachValid(numEachGame int, gameType string) bool {
	switch gameType {
	case "Lotofacil":
		if numEachGame >= 15 && numEachGame <= 18 {
			return true
		}
	case "Lotomania":
		if numEachGame == 50 {
			return true
		}
	case "Quina":
		if numEachGame >= 5 && numEachGame <= 15 {
			return true
		}
	case "Mega-Sena":
		if numEachGame >= 6 && numEachGame <= 15 {
			return true
		}
	case "Quina-Brasil":
		if numEachGame == 13 {
			return true
		}
	case "Quininha":
		if (numEachGame >= 15 && numEachGame <= 20) || numEachGame == 25 || numEachGame == 30 {
			return true
		}
	case "Seninha":
		if (numEachGame >= 14 && numEachGame <= 20) || numEachGame == 25 || numEachGame == 30 {
			return true
		}
	}
	return false
}

// IsValidGame reports whether nums is a well-formed game of gameType: an
// allowed amount of numbers, all within the game range and none repeated.
func IsValidGame(gameType string, nums []int) bool {
	r, ok := Games[gameType]
	if !ok || !IsNumEachValid(len(nums), gameType) {
		return false
	}
	seen := make(map[int]bool, len(nums))
	for _, n := range nums {
		if n < r.Min || n > r.Max || seen[n] {
			return false
		}
		seen[n] = true
	}
	return true
}

func isValidNumbers(r MinMaxRange, numbers []int) bool {
	minRange, maxRange := r.Min, r.Max
	for _, num := range numbers {
		if num < minRange || num > maxRange {
			return false
		}
	}
	return true
}

// isValidNumGames reports whether numGames distinct games can be drawn when
// need numbers are chosen per game out of available candidates, i.e. whether
// numGames <= C(available, need).
func isValidNumGames(numGames int64, available, need int) bool {
	if need < 0 || need > available {
		return false
	}
	if available-need < need {
		need = available - need
	}

	// Multiplicative formula with interleaved division: after step i, nCr holds
	// C(available-need+i, i), which is an integer and never decreases. Returning
	// as soon as it reaches numGames keeps the product below numGames*available,
	// so int64 cannot overflow for any sane numGames.
	nCr := int64(1)
	for i := 1; i <= need; i++ {
		if nCr >= numGames {
			return true
		}
		nCr = nCr * int64(available-need+i) / int64(i)
	}

	return numGames <= nCr
}

// validateWeightedIntersection ensures every number appears at most once
// across the four classification lists (fixed, excluded, favored, disfavored),
// rejecting both repeats inside one list and overlaps between lists.
func validateWeightedIntersection(fixed, excluded, favored, disfavored []int) error {
	seen := make(map[int]string, len(fixed)+len(excluded)+len(favored)+len(disfavored))
	lists := []struct {
		name    string
		numbers []int
	}{
		{"fixed", fixed},
		{"excluded", excluded},
		{"favored", favored},
		{"disfavored", disfavored},
	}
	for _, list := range lists {
		for _, n := range list.numbers {
			if l, ok := seen[n]; ok {
				if l == list.name {
					return InvalidDTOError{Message: fmt.Sprintf("number %d appears more than once in %s", n, l)}
				}
				return InvalidDTOError{Message: fmt.Sprintf("number %d appears in both %s and %s", n, list.name, l)}
			}
			seen[n] = list.name
		}
	}
	return nil
}

func validateInputDTO(dto LottoInputDTO) error {
	if dto.NumGames == nil || dto.NumEachGame == nil || dto.GameType == nil {
		return MissingFieldsError{}
	}
	return validateInput(LottoInput{
		NumGames:          *dto.NumGames,
		NumEachGame:       *dto.NumEachGame,
		FixedNumbers:      dto.FixedNumbers,
		FavoredNumbers:    dto.FavoredNumbers,
		DisfavoredNumbers: dto.DisfavoredNumbers,
		ExcludedNumbers:   dto.ExcludedNumbers,
		GameType:          *dto.GameType,
	})
}

func validateInput(in LottoInput) error {
	r, ok := Games[in.GameType]
	if !ok {
		return InvalidDTOError{Message: "invalid game type"}
	}

	if in.NumGames <= 0 {
		return InvalidDTOError{Message: "number of games should be greater than zero"}
	}

	if in.NumGames > MaxNumGames {
		return InvalidDTOError{Message: fmt.Sprintf("number of games cannot be greater than %d", MaxNumGames)}
	}

	if len(in.FixedNumbers) > in.NumEachGame {
		return InvalidDTOError{Message: "amount of fixed numbers cannot be greater than picked numbers"}
	}

	if !IsNumEachValid(in.NumEachGame, in.GameType) {
		return InvalidDTOError{Message: "amount of picked numbers should be within a valid range"}
	}

	if !isValidNumbers(r, in.FixedNumbers) {
		return InvalidDTOError{Message: "some fixed numbers are invalid -- choose numbers within a valid range"}
	}

	if !isValidNumbers(r, in.FavoredNumbers) {
		return InvalidDTOError{Message: "some favored numbers are invalid -- choose numbers within a valid range"}
	}

	if !isValidNumbers(r, in.DisfavoredNumbers) {
		return InvalidDTOError{Message: "some disfavored numbers are invalid -- choose numbers within a valid range"}
	}

	if !isValidNumbers(r, in.ExcludedNumbers) {
		return InvalidDTOError{Message: "some excluded numbers are invalid -- choose numbers within a valid range"}
	}

	// Must run before the counts below, which assume every listed number is distinct.
	if err := validateWeightedIntersection(in.FixedNumbers, in.ExcludedNumbers, in.FavoredNumbers, in.DisfavoredNumbers); err != nil {
		return err
	}

	available := r.Size() - len(in.FixedNumbers) - len(in.ExcludedNumbers)
	need := in.NumEachGame - len(in.FixedNumbers)
	if available < need {
		return InvalidDTOError{Message: "too many excluded numbers -- not enough numbers left to fill a game"}
	}

	if !isValidNumGames(int64(in.NumGames), available, need) {
		return InvalidDTOError{Message: "number of games is invalid -- not enough distinct games exist with the given fixed and excluded numbers"}
	}

	return nil
}
