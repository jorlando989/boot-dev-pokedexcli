package main

import (
	"time"

	"github.com/jorlando989/pokedexcli/internal/pokeapi"
)

func main() {
	pokeClient := pokeapi.NewClient(5*time.Second, 10*time.Second)
	config := &config{
		pokeapiClient: pokeClient,
	}
	startRepl(config)
}
