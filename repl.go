package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

type config struct {
	Next     string
	Previous string
}

type locationResult struct {
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

var commands map[string]cliCommand

func cleanInput(test string) []string {
	return strings.Fields(strings.ToLower(test))
}

func commandExit(cfg *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("")

	for _, cmd := range commands {
		fmt.Printf("%s - %s\n", cmd.name, cmd.description)
	}

	return nil
}

func commandMap(cfg *config) error {
	if cfg.Next == "" {
		fmt.Println("No more results. Go back using the \"mapb\" command.")
		return nil
	}

	res, err := http.Get(cfg.Next)
	if err != nil {
		log.Fatal(err)
	}

	body, err := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode > 299 {
		log.Fatalf("Response failed with status code: %d and\nbody: %s\n", res.StatusCode, body)
	}
	if err != nil {
		log.Fatal(err)
	}

	lres := locationResult{}
	err = json.Unmarshal(body, &lres)
	if err != nil {
		fmt.Println(err)
	}

	cfg.Next = lres.Next
	cfg.Previous = lres.Previous

	for _, result := range lres.Results {
		fmt.Println(result.Name)
	}

	return nil
}

func commandMapBack(cfg *config) error {
	if cfg.Previous == "" {
		fmt.Println("No more results. Go forth using the \"map\" command.")
		return nil
	}

	res, err := http.Get(cfg.Previous)
	if err != nil {
		log.Fatal(err)
	}

	body, err := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode > 299 {
		log.Fatalf("Response failed with status code: %d and\nbody: %s\n", res.StatusCode, body)
	}
	if err != nil {
		log.Fatal(err)
	}

	lres := locationResult{}
	err = json.Unmarshal(body, &lres)
	if err != nil {
		fmt.Println(err)
	}

	cfg.Next = lres.Next
	cfg.Previous = lres.Previous

	for _, result := range lres.Results {
		fmt.Println(result.Name)
	}

	return nil
}
