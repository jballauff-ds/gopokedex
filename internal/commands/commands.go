package commands

import (
	"github.com/jballauff-ds/gopokedex/internal/api"
	"github.com/jballauff-ds/gopokedex/internal/state"
	"github.com/jballauff-ds/gopokedex/internal/logic"
	"fmt"
	"os"
	"errors"
)

func Exit(s *state.State, args ...string) error {
	fmt.Printf("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func Help(s *state.State, args ...string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("")
	commands := Get()
	for name, comm := range commands {
		fmt.Printf("%s:\t%s\n", name, comm.Description)
	}
	return nil
}

func Map(s *state.State, args ...string) error {
	if s.NextLocationAreaPage == nil {
		return errors.New("you're on the last page")
	}
	page, err := api.GetNamedResultsPage(*s.NextLocationAreaPage, s.GetCache())
	if err != nil {
		return err
	}
	for i := range page.Results {
		fmt.Println(page.Results[i].Name)
	}
	s.SetNextLocationAreaPage(page.Next)
	s.SetPrevLocationAreaPage(page.Previous)
	return nil
}

func Mapb(s *state.State, args ...string) error {
	if s.PrevLocationAreaPage == nil {
		return errors.New("you're on the first page")
	}
	page, err := api.GetNamedResultsPage(*s.PrevLocationAreaPage, s.GetCache())
	if err != nil {
		return err
	}
	for i := range page.Results {
		fmt.Println(page.Results[i].Name)
	}
	s.SetNextLocationAreaPage(page.Next)
	s.SetPrevLocationAreaPage(page.Previous)
	return nil
}

func Explore(s *state.State, args ...string) error {
	if len(args) < 1 {
		return errors.New("No location-area name provided")
	}
	fmt.Printf("Exploring %s...\n", args[0])
	location, err := api.GetLocationArea(args[0], s.GetCache())
	if err != nil {
		return err
	}
	fmt.Println("Found Pokemon:")
	for i := range location.PokemonEncounters {
		fmt.Printf("- %s\n", location.PokemonEncounters[i].Pokemon.Name)
	}
	return nil
}

func Catch(s *state.State, args ...string) error {
	if len(args) < 1 {
		return errors.New("No Pokemon name provided")
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", args[0])
	pokemon, err := api.GetPokemon(args[0], s.GetCache())
	if err != nil {
		return err
	}
	if logic.CatchPokemon(pokemon.BaseExperience) {
		fmt.Printf("%s was caught!\n", args[0])
		fmt.Println("You may now inspect it with the inspect command.")
		s.AddPokemon(pokemon)
	} else {
		fmt.Printf("%s escaped!\n", args[0])
	}
	return nil
}

func Inspect(s *state.State, args ...string) error {
	if len(args) < 1 {
		return errors.New("No Pokemon name provided")
	}
	pokemon, cought := s.GetPokemon(args[0])
	if !cought {
		return errors.New("You have not cought this Pokemon yet")
	}
	logic.ShowPokemon(pokemon)
	return nil
}

func Pokedex(s *state.State, args ...string) error {
	fmt.Println("Your Pokedex:")
	for name, _ := range s.Pokedex {
		fmt.Printf("\t- %s\n", name)
	}
	return nil
}
