package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	commands = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays the names of 20 location areas in the Pokemon world. Each subsequent call to \"map\" should display the next 20 locations.",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Steps back from the \"map\" command. Displays the names of 20 location areas in the Pokemon world. Each subsequent call to \"mapb\" should display the previous 20 locations.",
			callback:    commandMapBack,
		},
	}
	cfg := config{
		Next:     "https://pokeapi.co/api/v2/location-area",
		Previous: "",
	}
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break
		}

		input := cleanInput(scanner.Text())
		command, ok := commands[input[0]]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		err := command.callback(&cfg)
		if err != nil {
			fmt.Println("Error:", err)
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Println(err)
	}
}
