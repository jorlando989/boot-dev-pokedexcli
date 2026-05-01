package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) GetPokemonInfo(pokemonName string) (PokemonInfoResponse, error) {
	url := baseURL + "/pokemon/" + pokemonName

	//if a response is cached, use that instead
	cachedResponse, exists := c.cache.Get(url)
	if exists {
		response := PokemonInfoResponse{}
		err := json.Unmarshal(cachedResponse, &response)
		if err != nil {
			return PokemonInfoResponse{}, err
		}
		return response, nil
	}

	res, err := http.Get(url)
	if err != nil {
		return PokemonInfoResponse{}, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return PokemonInfoResponse{}, err
	}

	response := PokemonInfoResponse{}
	err = json.Unmarshal(body, &response)
	if err != nil {
		return PokemonInfoResponse{}, err
	}

	//save response to cache
	c.cache.Add(url, body)

	return response, nil
}
