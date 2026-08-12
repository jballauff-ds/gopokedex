package commands

import (
	"github.com/jballauff-ds/gopokedex/internal/state"
)

type CLIcommand struct {
	Description string
	Callback func(state *state.State) error
}

func Get() map[string]CLIcommand {
	return map[string]CLIcommand {
		"help": { Description: "Displays a help message", Callback: Help, },
		"exit": { Description: "Exit the Pokedex", Callback: Exit, },
		"map": { Description: "Show next 20 location areas", Callback: Map, }, 
		"mapb": { Description: "Show previous 20 location areas", Callback: Mapb, }, 
	}
}
