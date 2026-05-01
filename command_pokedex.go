package main

import "fmt"

func commandPokedex(config *config, args []string) error {
	fmt.Printf("Your Pokedex:\n")
	for _, entry := range config.pokeapiClient.GetAllPokedexEntryNames() {
		fmt.Printf("  - %v\n", entry)
	}
	return nil
}
