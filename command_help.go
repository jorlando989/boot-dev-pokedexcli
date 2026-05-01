package main

import "fmt"

func commandHelp(config *config, args []string) error {
	fmt.Print("Welcome to the Pokedex!\nUsage:\n\n")
	commandList, err := getCommands()
	if err != nil {
		return err
	}
	for _, command := range commandList {
		fmt.Printf("%v: %v\n", command.name, command.description)
	}
	return nil
}
