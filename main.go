package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	initRepl()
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

		err := command.callback()
		if err != nil {
			fmt.Println("Error:", err)
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Println(err)
	}
}
