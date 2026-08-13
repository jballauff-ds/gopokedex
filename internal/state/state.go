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
	Pokedex map[string]*api.Pokemon
}

func NewState(cacheIntervalSeconds int) State {
	cache := pokecache.NewCache(time.Duration(cacheIntervalSeconds) * time.Second)
	return State {
		cache: &cache,
		NextLocationAreaPage: api.GetURL("LocationArea"),
		Pokedex: make(map[string]*api.Pokemon),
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

func (s *State) AddPokemon(pokemon *api.Pokemon) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Pokedex[pokemon.Name] = pokemon
}

func (s *State) GetPokemon(name string) (*api.Pokemon, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	pokemon, ok := s.Pokedex[name]
	return pokemon, ok
}

func (s *State) GetCache() *pokecache.Cache {
	return s.cache
}
