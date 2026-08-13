package api

import (
	"io"
	"errors"
	"net/http"
	"encoding/json"
	"github.com/jballauff-ds/gopokedex/internal/pokecache"
)

func GetNamedResultsPage(url string, cache *pokecache.Cache) (*NamedResultsPage, error) {
	var page NamedResultsPage
	if err := loadCache(url, &page, cache); err == nil {
		return &page, nil
	}
	if err := getModel(url, &page, cache); err != nil {
		return nil, err
	}
	return &page, nil
}

func GetLocationArea(name string, cache *pokecache.Cache) (*LocationArea, error) {
	url := *GetURL("LocationArea") + "/" + name
	var location LocationArea
	if err := loadCache(url, &location, cache); err == nil {
		return &location, nil
	}
	if err := getModel(url, &location, cache); err != nil {
		return nil, err
	}
	return &location, nil
}

func GetPokemon(name string, cache *pokecache.Cache) (*Pokemon, error) {
	url := *GetURL("Pokemon") + "/" + name
	var pokemon Pokemon
	if err := loadCache(url, &pokemon, cache); err == nil {
		return &pokemon, nil
	}
	if err := getModel(url, &pokemon, cache); err != nil {
		return nil, err
	}
	return &pokemon, nil
}

func loadCache(url string, model any, cache *pokecache.Cache) error {
	cachedRes, cached := cache.Get(url)
	if !cached {
		return errors.New("Not cached")
	}
	err := json.Unmarshal(cachedRes, &model)
	return err
}

func getModel(url string, model any, cache *pokecache.Cache) error {
	res, err := http.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode > 299 || res.StatusCode < 200 {
		return errors.New(res.Status)
	}
	modelBuffer, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(modelBuffer, model); err != nil { 
		return err
	}
	cache.Add(url, modelBuffer)
	return nil
}
