package api

const (
	baseURL = "https://pokeapi.co/api/v2" 
	locationAreaURL = baseURL + "/" + "location-area"
	pokemonURL = baseURL + "/" + "pokemon"
)

func GetURL(name string) *string {
	var url string
	switch name {
	case "LocationArea":
		url = locationAreaURL
		break
	case "Pokemon":
		url = pokemonURL
		break
	default:
		url = baseURL
		break
	}
	return &url
}
