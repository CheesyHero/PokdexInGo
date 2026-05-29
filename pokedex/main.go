package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"project2/internal/pokecache"
	"time"
)

func main() {
	cfg := &config{
		nextLocationAreaURL: "https://pokeapi.co/api/v2/location-area/",
		cache:               pokecache.NewCache(5 * time.Second),
	}

	startRepl(cfg)
}

type locationAreaResponse struct {
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func commandExit(cfg *config, args []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, args []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()

	for _, command := range getCommands() {
		fmt.Printf("%s: %s\n", command.name, command.description)
	}

	return nil
}

func commandMap(cfg *config, args []string) error {
	if cfg.nextLocationAreaURL == "" {
		fmt.Println("no next page")
		return nil
	}

	return fetchAndPrintLocationAreas(cfg, cfg.nextLocationAreaURL)
}

func commandMapb(cfg *config, args []string) error {
	if cfg.previousLocationAreaURL == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	return fetchAndPrintLocationAreas(cfg, cfg.previousLocationAreaURL)
}
func commandExplore(cfg *config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("you must provide a location area")
	}

	areaName := args[0]
	url := "https://pokeapi.co/api/v2/location-area/" + areaName

	fmt.Printf("Exploring %s...\n", areaName)

	data, ok := cfg.cache.Get(url)
	if !ok {
		res, err := http.Get(url)
		if err != nil {
			return err
		}
		defer res.Body.Close()

		if res.StatusCode > 299 {
			return fmt.Errorf("bad status code: %d", res.StatusCode)
		}

		data, err = io.ReadAll(res.Body)
		if err != nil {
			return err
		}

		cfg.cache.Add(url, data)
	}

	var exploreResp locationAreaExploreResponse
	if err := json.Unmarshal(data, &exploreResp); err != nil {
		return err
	}

	fmt.Println("Found Pokemon:")
	for _, encounter := range exploreResp.PokemonEncounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}

	return nil
}

func fetchAndPrintLocationAreas(cfg *config, url string) error {
	data, ok := cfg.cache.Get(url)
	if !ok {
		res, err := http.Get(url)
		if err != nil {
			return err
		}
		defer res.Body.Close()

		if res.StatusCode > 299 {
			return fmt.Errorf("bad status code: %d", res.StatusCode)
		}

		data, err = io.ReadAll(res.Body)
		if err != nil {
			return err
		}

		cfg.cache.Add(url, data)
	}

	var locationResp locationAreaResponse
	if err := json.Unmarshal(data, &locationResp); err != nil {
		return err
	}

	cfg.nextLocationAreaURL = ""
	cfg.previousLocationAreaURL = ""

	if locationResp.Next != nil {
		cfg.nextLocationAreaURL = *locationResp.Next
	}

	if locationResp.Previous != nil {
		cfg.previousLocationAreaURL = *locationResp.Previous
	}

	for _, location := range locationResp.Results {
		fmt.Println(location.Name)
	}

	return nil
}
