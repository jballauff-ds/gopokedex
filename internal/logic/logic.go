package logic

import (
	"fmt"
	"math/rand"
	"github.com/jballauff-ds/gopokedex/internal/api"
)

/*func CatchPokemon(base int, s *state.State) bool {
	if rand.Intn(100) <= s.CritChance {
		return true
	}
	return (rand.Intn(s.Power) + s.Luck) >= base
}*/

func CatchPokemon(base int) bool {
	return rand.Intn(400) >= base
}

func ShowPokemon(pokemon *api.Pokemon) {
	stats := make(map[string]int)
	for i := range pokemon.Stats {
		statStruct := pokemon.Stats[i]
		stats[statStruct.Stat.Name] = statStruct.BaseStat
	}
	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)
	fmt.Println("Stats:")
	fmt.Printf("\t-hp: %d\n", stats["hp"])
	fmt.Printf("\t-attack: %d\n", stats["attack"])
	fmt.Printf("\t-defense: %d\n", stats["defense"])
	fmt.Printf("\t-special-attack: %d\n", stats["special-attack"])
	fmt.Printf("\t-special-defense: %d\n", stats["special-defense"])
	fmt.Printf("\t-speed: %d\n", stats["speed"])
	fmt.Println("Types:")
	for i := range pokemon.Types {
		fmt.Printf("\t- %s\n", pokemon.Types[i].Type.Name)
	}
}
