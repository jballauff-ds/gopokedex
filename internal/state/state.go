package state

import (
	"github.com/jballauff-ds/gopokedex/internal/api"
	"github.com/jballauff-ds/gopokedex/internal/pokecache"
	"sync"
	"time"
)

type State struct {
	mu sync.RWMutex
	cache *pokecache.Cache 
	NextLocationAreaPage *string
	PrevLocationAreaPage *string
}

func NewState(cacheIntervalSeconds int) State {
	cache := pokecache.NewCache(time.Duration(cacheIntervalSeconds) * time.Second)
	return State {
		cache: &cache,
		NextLocationAreaPage: api.GetURL("LocationArea"),
	}
}

func (s *State) SetNextLocationAreaPage(page *string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if page == nil {
		s.NextLocationAreaPage = nil
	} else {
		s.NextLocationAreaPage = page
	}
}

func (s *State) SetPrevLocationAreaPage(page *string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if page == nil {
		s.PrevLocationAreaPage = nil
	} else {
		s.PrevLocationAreaPage = page
	}
}

func (s *State) GetCache() *pokecache.Cache {
	return s.cache
}
