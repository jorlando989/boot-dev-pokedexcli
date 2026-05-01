package main

import (
	"errors"
	"fmt"
)

func commandInspect(config *config, args []string) error {
	if len(args) != 1 {
		return errors.New("no pokemon provided")
	}

	pokemonEntry, exists := config.pokeapiClient.SearchPokedex(args[0])
	if !exists {
		fmt.Printf("you have not caught that pokemon\n")
		return nil
	}

	fmt.Printf("Name: %v\nHeight: %v\nWeight: %v\nStats:\n", pokemonEntry.Name, pokemonEntry.Height, pokemonEntry.Weight)
	for _, stat := range pokemonEntry.Stats {
		fmt.Printf("  -%v: %v\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Printf("Types:\n")
	for _, typeEntry := range pokemonEntry.Types {
		fmt.Printf("  - %v\n", typeEntry.Type.Name)
	}

	return nil
}
