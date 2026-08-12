package api

import (
	"io"
	"net/http"
	"encoding/json"
	"github.com/jballauff-ds/gopokedex/internal/pokecache"
)

func GetNamedResultsPage(url string, cache *pokecache.Cache) (NamedResultsPage, error) {
	cachedRes, cached := cache.Get(url)
	if cached { 
		var page NamedResultsPage
		if err := json.Unmarshal(cachedRes, &page); err == nil {
			return page, nil
		}
	}
	res, err := http.Get(url)
	if err != nil {
		return NamedResultsPage{}, err
	}
	defer res.Body.Close()
	pageBuffer, err := io.ReadAll(res.Body)
	if err != nil {
		return NamedResultsPage{}, err
	}
	var page NamedResultsPage
	if err := json.Unmarshal(pageBuffer, &page); err != nil { 
		return NamedResultsPage{}, err
	}
	cache.Add(url, pageBuffer)
	return page, nil
}
