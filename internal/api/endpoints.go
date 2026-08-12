package api

const (
	baseURL = "https://pokeapi.co/api/v2/" 
	locationAreaURL = baseURL + "location-area/"
)

func GetURL(name string) *string {
	var url string
	switch name {
	case "LocationArea":
		url = locationAreaURL
		break
	default:
		url = baseURL
		break
	}
	return &url
}
