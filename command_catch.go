package main

import (
	"errors"
	"fmt"
	"math/rand/v2"
)

func commandCatch(config *config, args []string) error {
	if len(args) != 1 {
		return errors.New("no pokemon provided")
	}

	pokemonInfo, err := config.pokeapiClient.GetPokemonInfo(args[0])
	if err != nil {
		return err
	}

	catchChance := pokemonInfo.BaseExperience
	attemptCatch := rand.IntN(800)

	fmt.Printf("Throwing a Pokeball at %v...\n", args[0])
	if attemptCatch >= catchChance {
		err := config.pokeapiClient.AddPokemonToPokedex(pokemonInfo)
		if err != nil {
			return err
		}
		fmt.Printf("%v was caught!\n", args[0])
		fmt.Printf("You may now inspect it with the inspect command.\n")
	} else {
		fmt.Printf("%v escaped!\n", args[0])
	}

	return nil
}
