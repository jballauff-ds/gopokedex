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
		in := repl.CleanInput(scanner.Text())[0]
		comm, ok := commands[in]
		if !ok {
			fmt.Println("Unknown command")
		} else { 
			err := comm.Callback(&state)
			if err != nil {
				fmt.Println(err)
			}
		}
		fmt.Print("Pokedex > ")
	}
}
