package state

import (
	"github.com/jballauff-ds/gopokedex/internal/api"
)

type State struct {
	NextLocationAreaPage *string
	PrevLocationAreaPage *string
}

func NewState() State {
	return State {
		NextLocationAreaPage: api.GetURL("LocationArea"),
	}
}

func (s *State) SetNextLocationAreaPage(page *string) {
	if page == nil {
		s.NextLocationAreaPage = nil
	} else {
		s.NextLocationAreaPage = page
	}
}

func (s *State) SetPrevLocationAreaPage(page *string) {
	if page == nil {
		s.PrevLocationAreaPage = nil
	} else {
		s.PrevLocationAreaPage = page
	}
}
