package main

import (
	"errors"
	"fmt"
)

func commandExplore(config *config, args []string) error {
	if len(args) != 1 {
		return errors.New("no location provided")
	}
	response, err := config.pokeapiClient.GetPokemonInLocation(args[0])
	if err != nil {
		return err
	}

	fmt.Printf("Exploring %v...\n", args[0])
	for _, pokemon := range response {
		fmt.Printf(" - %v\n", pokemon)
	}
	return nil
}
