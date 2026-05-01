package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/jorlando989/pokedexcli/internal/pokeapi"
)

func startRepl(config *config) {
	commandList, err := getCommands()
	if err != nil {
		fmt.Print("error retrieving commands")
		return
	}

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		userInput := cleanInput(scanner.Text())
		command, exists := commandList[userInput[0]]
		if !exists {
			fmt.Print("Unknown command\n")
		} else if len(command.args) > 0 {
			if len(userInput)-1 != len(command.args) {
				fmt.Print("incorrect number of arguments provided\n")
				continue
			}
			args := []string{}
			for i := 0; i < len(command.args); i++ {
				args = append(args, userInput[i+1])
			}
			err := command.callback(config, args)
			if err != nil {
				fmt.Printf("an error occurred: %v\n", err)
			}
		} else {
			err := command.callback(config, nil)
			if err != nil {
				fmt.Printf("an error occurred: %v\n", err)
			}
		}
	}
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, []string) error
	args        []string
}

func getCommands() (map[string]cliCommand, error) {
	commandList := map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
			args:        []string{},
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
			args:        []string{},
		},
		"map": {
			name:        "map",
			description: "Displays the names of the next 20 locations in the Pokemon world",
			callback:    commandMap,
			args:        []string{},
		},
		"mapb": {
			name:        "mapb",
			description: "Displays previous 20 locations in the Pokemon world",
			callback:    commandMapb,
			args:        []string{},
		},
		"explore": {
			name:        "explore",
			description: "Lists all pokemon in a given location",
			callback:    commandExplore,
			args:        []string{"locationName"},
		},
		"catch": {
			name:        "catch",
			description: "Attempts to catch the given pokemon",
			callback:    commandCatch,
			args:        []string{"pokemonName"},
		},
		"inspect": {
			name:        "inspect",
			description: "Provides details about a given pokemon if it has been caught",
			callback:    commandInspect,
			args:        []string{"pokemonName"},
		},
		"pokedex": {
			name:        "pokedex",
			description: "Shows all pokemon currently in the pokedex",
			callback:    commandPokedex,
			args:        []string{},
		},
	}
	return commandList, nil
}

func cleanInput(test string) []string {
	words := strings.Fields(strings.ToLower(test))
	return words
}

type config struct {
	pokeapiClient pokeapi.Client
	Next          *string
	Previous      *string
}
