package pokeapi

import (
	"fmt"
	"net/http"
	"time"

	"github.com/jorlando989/pokedexcli/internal/pokecache"
)

type Client struct {
	httpClient http.Client
	cache      *pokecache.Cache
	pokedex    map[string]PokemonInfoResponse
}

func NewClient(timeout, interval time.Duration) Client {
	return Client{
		httpClient: http.Client{
			Timeout: timeout,
		},
		cache:   pokecache.NewCache(interval),
		pokedex: map[string]PokemonInfoResponse{},
	}
}

func (c *Client) AddPokemonToPokedex(pokemon PokemonInfoResponse) error {
	_, exists := c.pokedex[pokemon.Name]
	if exists {
		return fmt.Errorf("%v already caught", pokemon.Name)
	}
	c.pokedex[pokemon.Name] = pokemon
	return nil
}

func (c *Client) SearchPokedex(pokemonName string) (PokemonInfoResponse, bool) {
	pokemonEntry, exists := c.pokedex[pokemonName]
	if !exists {
		return PokemonInfoResponse{}, false
	}
	return pokemonEntry, true
}

func (c *Client) GetAllPokedexEntryNames() []string {
	allPokedexNames := []string{}
	for key, _ := range c.pokedex {
		allPokedexNames = append(allPokedexNames, key)
	}
	return allPokedexNames
}
