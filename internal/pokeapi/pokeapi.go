package pokeapi

import (
	"net/http"
	"io"
	"encoding/json"
)

type LocationAreasResponse struct {
	Count		int				`json:"count"`
    Next		string			`json:"next"`
    Previous	*string			`json:"previous"`
	Results		[]LocationArea	`json:"results"`
}

type LocationArea struct {
	Name		string	`json:"name"`
	URL			string	`json:"url"`
}

func GetLocationAreas (url string) (LocationAreasResponse, error) {
	resp, err := http.Get(url)
	if err != nil {
		return LocationAreasResponse{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
        return LocationAreasResponse{}, err
}

var locationResp LocationAreasResponse
err = json.Unmarshal(body, &locationResp)
if err != nil {
    return LocationAreasResponse{}, err
}

return locationResp, nil
}