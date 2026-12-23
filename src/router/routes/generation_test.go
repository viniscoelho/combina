package routes

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"

	"combina/src/storage"
	"github.com/stretchr/testify/require"
)

func post(t *testing.T, h http.Handler, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(body)))
	return rec
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) generationResponse {
	t.Helper()
	var resp generationResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	return resp
}

func TestCreateCombo_FullResult(t *testing.T) {
	r := require.New(t)
	cb, err := storage.NewFakeLottoBacked()
	r.NoError(err)

	rec := post(t, NewCreateComboHandler(cb), `{"game_type":"Mega-Sena","num_games":5,"num_each":6}`)
	r.Equal(http.StatusCreated, rec.Code)

	resp := decode(t, rec)
	r.Equal(rec.Header().Get("Location"), resp.ID)
	r.Equal(5, resp.Requested)
	r.Equal(5, resp.Generated)
	r.Empty(resp.Warning)
	r.Len(resp.Numbers.Combination, 5)
}

func TestCreateCombo_InvalidInput(t *testing.T) {
	r := require.New(t)
	cb, err := storage.NewFakeLottoBacked()
	r.NoError(err)

	rec := post(t, NewCreateComboHandler(cb), `{"game_type":"Mega-Sena","num_games":5,"num_each":6,"fixed_numbers":[7,7]}`)
	r.Equal(http.StatusBadRequest, rec.Code)
	r.Equal("dto contains errors: number 7 appears more than once in fixed", rec.Body.String())
}

const lotofacil9to25 = `"game_type":"Lotofacil","num_each":15,"excluded_numbers":[1,2,3,4,5,6,7,8]`

func TestGenerateFrom_PartialResult(t *testing.T) {
	r := require.New(t)
	cb, err := storage.NewFakeLottoBacked()
	r.NoError(err)

	// 136 games exist over 9..25; the imported 16-number game covers 16 of them.
	body := `{` + lotofacil9to25 + `,"num_games":136,"existing_games":[[9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24]]}`
	rec := post(t, NewGenerateFromHandler(cb), body)
	r.Equal(http.StatusCreated, rec.Code)

	resp := decode(t, rec)
	r.Equal(136, resp.Requested)
	r.Equal(120, resp.Generated)
	r.Contains(resp.Warning, "only 120 of 136 games")
	r.Len(resp.Numbers.Combination, 1+120, "imported game is saved along with the generated ones")
	r.Equal(121, resp.Numbers.Rows)

	saved, err := cb.FetchCombination(resp.ID)
	r.NoError(err)
	r.Len(saved.Numbers.Combination, 121)
}

func TestGenerateFrom_NothingLeftToGenerate(t *testing.T) {
	r := require.New(t)
	cb, err := storage.NewFakeLottoBacked()
	r.NoError(err)

	body := `{` + lotofacil9to25 + `,"num_games":1,"existing_games":[[9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25]]}`
	rec := post(t, NewGenerateFromHandler(cb), body)
	r.Equal(http.StatusBadRequest, rec.Code)
	r.Contains(rec.Body.String(), "could not find enough distinct games")
}

func TestGenerateFrom_InvalidSeededGames(t *testing.T) {
	r := require.New(t)
	cb, err := storage.NewFakeLottoBacked()
	r.NoError(err)

	cases := map[string]string{
		"existing_games contains invalid games": `"existing_games":[[1,2,3]]`,
		"carry_games contains invalid games":    `"carry_games":[[9,9,10,11,12,13,14,15,16,17,18,19,20,21,22]]`,
	}
	for want, seeds := range cases {
		rec := post(t, NewGenerateFromHandler(cb), `{`+lotofacil9to25+`,"num_games":1,`+seeds+`}`)
		r.Equal(http.StatusBadRequest, rec.Code)
		r.Equal(want, rec.Body.String())
	}
}

func TestGenerateFrom_SavedSetHasNoDuplicateGames(t *testing.T) {
	game := `[9,10,11,12,13,14,15,16,17,18,19,20,21,22,23]`
	reversed := `[23,22,21,20,19,18,17,16,15,14,13,12,11,10,9]`
	cases := map[string]string{
		"repeated in existing_games":         `"existing_games":[` + game + `,` + reversed + `]`,
		"repeated in carry_games":            `"existing_games":[],"carry_games":[` + game + `,` + reversed + `]`,
		"in both existing and carry_games":   `"existing_games":[` + game + `],"carry_games":[` + reversed + `]`,
		"repeated carry, imported not saved": `"existing_games":[` + game + `],"carry_games":[` + game + `,` + reversed + `],"save_imported":false`,
	}
	for name, seeds := range cases {
		t.Run(name, func(t *testing.T) {
			r := require.New(t)
			cb, err := storage.NewFakeLottoBacked()
			r.NoError(err)

			rec := post(t, NewGenerateFromHandler(cb), `{`+lotofacil9to25+`,"num_games":3,`+seeds+`}`)
			r.Equal(http.StatusCreated, rec.Code)

			resp := decode(t, rec)
			r.Equal(3, resp.Generated)
			r.Len(resp.Numbers.Combination, 1+3, "the repeated game is saved once, along with the generated ones")
			r.Equal(len(resp.Numbers.Combination), resp.Numbers.Rows)

			seen := make(map[string]bool)
			for _, g := range resp.Numbers.Combination {
				sorted := append([]int(nil), g...)
				sort.Ints(sorted)
				key := fmt.Sprint(sorted)
				r.False(seen[key], "game %v saved more than once in %v", g, resp.Numbers.Combination)
				seen[key] = true
			}
		})
	}
}
