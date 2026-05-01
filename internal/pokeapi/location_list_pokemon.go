package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) GetPokemonInLocation(location string) ([]string, error) {
	url := baseURL + "/location-area/" + location

	//if a response is cached, use that instead
	cachedResponse, exists := c.cache.Get(url)
	if exists {
		response := LocationAreaResponse{}
		err := json.Unmarshal(cachedResponse, &response)
		if err != nil {
			return []string{}, err
		}
		return getPokemonNames(response.PokemonEncounters), nil
	}

	res, err := http.Get(url)
	if err != nil {
		return []string{}, err
	}
	defer res.Body.Close()

	if res.StatusCode == 404 {
		return []string{}, fmt.Errorf("location area %q not found", location)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return []string{}, err
	}

	response := LocationAreaResponse{}
	err = json.Unmarshal(body, &response)
	if err != nil {
		return []string{}, err
	}

	//save response to cache
	c.cache.Add(url, body)

	return getPokemonNames(response.PokemonEncounters), nil
}

func getPokemonNames(encounters []PokemonEncounter) []string {
	pokemonNames := []string{}
	for _, encounter := range encounters {
		pokemonNames = append(pokemonNames, encounter.Pokemon.Name)
	}
	return pokemonNames
}
