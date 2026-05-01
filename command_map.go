package main

import (
	"fmt"
)

func commandMap(config *config, args []string) error {
	response, err := config.pokeapiClient.GetLocations(config.Next)
	if err != nil {
		return err
	}

	config.Next = response.Next
	config.Previous = response.Previous

	for _, location := range response.Results {
		fmt.Printf("%v\n", location.Name)
	}
	return nil
}

func commandMapb(config *config, args []string) error {
	response, err := config.pokeapiClient.GetLocations(config.Previous)
	if err != nil {
		return err
	}

	config.Next = response.Next
	config.Previous = response.Previous

	for _, location := range response.Results {
		fmt.Printf("%v\n", location.Name)
	}
	return nil
}
