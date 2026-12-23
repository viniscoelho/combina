package routes

import (
	"encoding/json"
	"io/ioutil"
	"log"
	"net/http"

	"combina/src/types"
)

const idRouteVar = "id"

type createCombo struct {
	cb types.LottoCombinator
}

func NewCreateComboHandler(cb types.LottoCombinator) *createCombo {
	return &createCombo{cb}
}

func (h createCombo) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	log.Printf("%s request received at %s", http.MethodPost, r.URL.RequestURI())

	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		log.Printf("An error occurred: %s", err)
		rw.WriteHeader(http.StatusInternalServerError)
		rw.Write([]byte("internal server error"))
		return
	}

	dto := types.LottoInputDTO{}
	err = json.Unmarshal(body, &dto)
	if err != nil {
		log.Printf("An error occurred during unmarshal: %s", err)
		rw.WriteHeader(http.StatusInternalServerError)
		rw.Write([]byte("internal server error"))
		return
	}

	lottoInput, err := types.NewLottoInput(dto)
	if err != nil {
		log.Printf("An error occurred: %s", err)

		switch err.(type) {
		case types.MissingFieldsError, types.InvalidDTOError:
			rw.WriteHeader(http.StatusBadRequest)
			rw.Write([]byte(err.Error()))
		default:
			rw.WriteHeader(http.StatusInternalServerError)
			rw.Write([]byte("internal server error"))
		}

		return
	}

	gen, err := types.NewGameGenerator(lottoInput, nil)
	if err != nil {
		log.Printf("validation error: %s", err)
		rw.WriteHeader(http.StatusBadRequest)
		rw.Write([]byte(err.Error()))
		return
	}

	lotto, err := gen.GenerateLottoCombination()
	if err != nil {
		log.Printf("generation error: %s", err)
		switch err.(type) {
		case types.GenerationExhaustedError:
			rw.WriteHeader(http.StatusBadRequest)
			rw.Write([]byte(err.Error()))
		default:
			rw.WriteHeader(http.StatusInternalServerError)
			rw.Write([]byte("internal server error"))
		}
		return
	}
	err = h.cb.AddCombination(lotto)
	if err != nil {
		log.Printf("An error occurred: %s", err)

		switch err.(type) {
		case types.CombinationAlreadyExistsError:
			rw.WriteHeader(http.StatusConflict)
			rw.Write([]byte("combination already exists"))
		default:
			rw.WriteHeader(http.StatusInternalServerError)
			rw.Write([]byte("internal server error"))
		}

		return
	}

	log.Printf("Combination %s successfully created with %d of %d games", lotto.ID, lotto.Numbers.Rows, lottoInput.NumGames)

	content, err := json.Marshal(newGenerationResponse(lotto, lottoInput.NumGames, lotto.Numbers.Rows))
	if err != nil {
		log.Printf("marshal error: %s", err)
		rw.WriteHeader(http.StatusInternalServerError)
		rw.Write([]byte("internal server error"))
		return
	}

	rw.Header().Set("Content-Type", "application/json")
	rw.Header().Add("Location", lotto.ID)
	rw.WriteHeader(http.StatusCreated)
	rw.Write(content)
}
