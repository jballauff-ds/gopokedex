package commands

import (
	"github.com/jballauff-ds/gopokedex/internal/api"
	"github.com/jballauff-ds/gopokedex/internal/state"
	"fmt"
	"os"
	"errors"
)

func Exit(s *state.State) error {
	fmt.Printf("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func Help(s *state.State) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("")
	commands := Get()
	for name, comm := range commands {
		fmt.Printf("%s:\t%s\n", name, comm.Description)
	}
	return nil
}

func Map(s *state.State) error {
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

func Mapb(s *state.State) error {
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

