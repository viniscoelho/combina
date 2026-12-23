package routes

import (
	"fmt"

	"combina/src/types"
)

// generationResponse is returned by the endpoints that generate games. The
// Lotto fields stay at the top level so clients reading a plain Lotto keep
// working; Generated can be lower than Requested when the input does not allow
// that many distinct games, in which case Warning explains it.
type generationResponse struct {
	types.Lotto
	Requested int    `json:"requested"`
	Generated int    `json:"generated"`
	Warning   string `json:"warning,omitempty"`
}

func newGenerationResponse(lotto types.Lotto, requested, generated int) generationResponse {
	resp := generationResponse{Lotto: lotto, Requested: requested, Generated: generated}
	if generated < requested {
		resp.Warning = fmt.Sprintf("only %d of %d games could be generated -- to get more, request fewer games or use fewer fixed, excluded or imported games", generated, requested)
	}
	return resp
}
