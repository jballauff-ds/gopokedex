package main

import (
	"github.com/jballauff-ds/gopokedex/internal/commands"
	"github.com/jballauff-ds/gopokedex/internal/state"
	"github.com/jballauff-ds/gopokedex/internal/repl"
	"fmt"
	"os"
	"bufio"
)

func main() {
	state := state.NewState(5)
	commands := commands.Get()
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Pokedex > ")
	for scanner.Scan() {
		input := repl.CleanInput(scanner.Text())
		var args []string
		if len(input) > 1 {
			args = input[1:]
		} 
		comm, ok := commands[input[0]]
		if !ok {
			fmt.Println("Unknown command")
		} else { 
			err := comm.Callback(&state, args...)
			if err != nil {
				fmt.Println(err)
			}
		}
		fmt.Print("Pokedex > ")
	}
}
