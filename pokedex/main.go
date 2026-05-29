package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"project2/internal/pokecache"
	"time"
)

type Pokemon struct {
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`

	Stats []struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string `json:"name"`
		} `json:"stat"`
	} `json:"stats"`

	Types []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
}

type config struct {
	nextLocationAreaURL     string
	previousLocationAreaURL string
	cache                   *pokecache.Cache
	pokedex                 map[string]Pokemon
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, []string) error
}

type locationAreaExploreResponse struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

func main() {
	cfg := &config{
		nextLocationAreaURL: "https://pokeapi.co/api/v2/location-area/",
		cache:               pokecache.NewCache(5 * time.Second),
		pokedex:             make(map[string]Pokemon),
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

func commandCatch(cfg *config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("you must provide a pokemon name")
	}

	pokemonName := args[0]
	url := "https://pokeapi.co/api/v2/pokemon/" + pokemonName

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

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

	var pokemon Pokemon
	if err := json.Unmarshal(data, &pokemon); err != nil {
		return err
	}

	roll := rand.Intn(255)
	target := pokemon.BaseExperience / 2.0

	if roll >= target {

		cfg.pokedex[pokemon.Name] = pokemon
		fmt.Printf("%s was caught! (%v / %v) \n", pokemon.Name, roll, target)
		fmt.Println("You may now inspect it with the inspect command.")

		return nil
	}

	fmt.Printf("%s escaped! (%v / %v)\n", pokemon.Name, roll, target)
	return nil
}
func commandInspect(cfg *config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("you must provide a pokemon name")
	}

	name := args[0]

	pokemon, ok := cfg.pokedex[name]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)

	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}

	fmt.Println("Types:")
	for _, t := range pokemon.Types {
		fmt.Printf("  - %s\n", t.Type.Name)
	}

	return nil
}
func commandPokedex(cfg *config, args []string) error {
	fmt.Println("Your Pokedex:")

	for name := range cfg.pokedex {
		fmt.Printf(" - %s\n", name)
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
