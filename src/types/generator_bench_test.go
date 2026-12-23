package types

import "testing"

func BenchmarkGenerateLottoCombination(b *testing.B) {
	cases := map[string]LottoInput{
		"Lotomania": {NumGames: 1000, NumEachGame: 50, FavoredNumbers: seq(0, 9), DisfavoredNumbers: seq(10, 30), GameType: "Lotomania"},
		"Mega-Sena": {NumGames: 1000, NumEachGame: 6, GameType: "Mega-Sena"},
		"Lotofacil": {NumGames: 1000, NumEachGame: 15, GameType: "Lotofacil"},
	}
	for name, in := range cases {
		b.Run(name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				if _, err := mustNewGenerator(b, in, nil).GenerateLottoCombination(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
