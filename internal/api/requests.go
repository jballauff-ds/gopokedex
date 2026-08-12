package api

import (
	"net/http"
	"encoding/json"
)

func GetNamedResultsPage(url string) (NamedResultsPage, error) {
	res, err := http.Get(url)
	if err != nil {
		return NamedResultsPage{}, err
	}
	defer res.Body.Close()
	var page NamedResultsPage
	if err := json.NewDecoder(res.Body).Decode(&page); err != nil { 
		return NamedResultsPage{}, err
	}
	return page, nil
}
