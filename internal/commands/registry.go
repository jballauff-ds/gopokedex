package commands

import (
	"github.com/jballauff-ds/gopokedex/internal/state"
)

type CLIcommand struct {
	Description string
	Callback func(state *state.State, args ...string) error
}

func Get() map[string]CLIcommand {
	return map[string]CLIcommand {
		"help": { Description: "Displays a help message", Callback: Help, },
		"exit": { Description: "Exit the Pokedex", Callback: Exit, },
		"map": { Description: "Show next 20 location areas", Callback: Map, }, 
		"mapb": { Description: "Show previous 20 location areas", Callback: Mapb, }, 
		"explore": { Description: "Explore possible encounters in an area, provide area name as arg", Callback: Explore, }, 
		"catch": { Description: "catch <name>: try to catch Pokemon", Callback: Catch, }, 
		"inspect": { Description: "inspect <name>: show stats of Pokemon if it was already cought", Callback: Inspect, }, 
		"pokedex": { Description: "Show all Pokedex entries", Callback: Pokedex, }, 
	}
}
