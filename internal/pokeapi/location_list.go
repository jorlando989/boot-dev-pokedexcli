package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) GetLocations(pageURL *string) (LocationResponse, error) {
	url := baseURL + "/location-area"
	if pageURL != nil {
		url = *pageURL
	}

	//if a response is cached, use that instead
	cachedResponse, exists := c.cache.Get(url)
	if exists {
		response := LocationResponse{}
		err := json.Unmarshal(cachedResponse, &response)
		if err != nil {
			return LocationResponse{}, err
		}
		return response, nil
	}

	res, err := http.Get(url)
	if err != nil {
		return LocationResponse{}, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationResponse{}, err
	}

	response := LocationResponse{}
	err = json.Unmarshal(body, &response)
	if err != nil {
		return LocationResponse{}, err
	}

	//save response to cache
	c.cache.Add(url, body)

	return response, nil
}
