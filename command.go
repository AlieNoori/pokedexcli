package main

import (
	"fmt"
	"math/rand/v2"
	"net/url"
	"os"
)

const (
	EndpointLocationArea = "location-area"
	EndpointPokemon      = "pokemon"
)

type LocationArea struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		Url  string `json:"url"`
	} `json:"results"`
}

type AreaDetails struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

type Pokemon struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`
	Stats          []struct {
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

func (p Pokemon) String() string {
	var s string

	s += fmt.Sprintf("Name: %s\nHeight: %d\nWeight: %d\nStats:\n", p.Name, p.Height, p.Weight)

	for _, stat := range p.Stats {
		s += fmt.Sprintf(" -%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}

	s += "Types:\n"

	for _, t := range p.Types {
		s += fmt.Sprintf(" - %s\n", t.Type.Name)
	}

	return s
}

func commandExit(cfg *config, args []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)

	return nil
}

func commandHelp(cfg *config, args []string) error {
	fmt.Printf("Welcome to the Pokedex!\nUsage:\n\n")

	for name, cmd := range cfg.commands {
		fmt.Printf("%s: %s\n", name, cmd.description)
	}

	return nil
}

func commandMap(cfg *config, args []string) error {
	var response LocationArea

	if cfg.Next == "" {
		url, err := url.JoinPath(cfg.APIUrl, EndpointLocationArea)
		if err != nil {
			return err
		}

		cfg.Next = url
	}

	err := cfg.FetchJSON(cfg.Next, &response)
	if err != nil {
		return err
	}

	cfg.Previous = response.Previous
	cfg.Next = response.Next

	for _, result := range response.Results {
		fmt.Println(result.Name)
	}

	return nil
}

func commandMapB(cfg *config, args []string) error {
	var response LocationArea

	if cfg.Previous == "" {
		fmt.Println("Can't go back in map")
		return nil
	}
	err := cfg.FetchJSON(cfg.Previous, &response)
	if err != nil {
		return err
	}

	cfg.Previous = response.Previous
	cfg.Next = response.Next

	for _, result := range response.Results {
		fmt.Println(result.Name)
	}

	return nil
}

func commandExplore(cfg *config, args []string) error {
	location := args[0]

	var areaDetails AreaDetails

	url, err := url.JoinPath(cfg.APIUrl, EndpointLocationArea, location)
	if err != nil {
		return err
	}

	err = cfg.FetchJSON(url, &areaDetails)
	if err != nil {
		return err
	}

	fmt.Printf("Exploring %s...\nFound Pokemon:\n", location)
	for _, encounter := range areaDetails.PokemonEncounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}

	return nil
}

func commandCatch(cfg *config, args []string) error {
	pokemonName := args[0]

	url, err := url.JoinPath(cfg.APIUrl, EndpointPokemon, pokemonName)
	if err != nil {
		return err
	}

	var pokemon Pokemon

	err = cfg.FetchJSON(url, &pokemon)
	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)

	_, ok := cfg.userPokedex[pokemonName]
	isCought := rand.IntN(pokemon.BaseExperience+1) == pokemon.BaseExperience || ok
	if !isCought {
		fmt.Printf("%s escaped!\n", pokemon.Name)
	} else {
		fmt.Printf("%s was caught!\nYou may now inspect it with the inspect command.\n", pokemon.Name)

		cfg.userPokedex[pokemon.Name] = pokemon
	}

	return nil
}

func commandInspect(cfg *config, args []string) error {
	pokemonName := args[0]

	pokemon, exists := cfg.userPokedex[pokemonName]
	if !exists {
		fmt.Printf("you have not caught that pokemon\n")
	} else {
		fmt.Println(pokemon)
	}

	return nil
}

func commandPokedex(cfg *config, args []string) error {
	var s string
	if len(cfg.userPokedex) == 0 {
		s = "Your Pokedex is empty!\n"
	} else {
		s = "Your Pokedex:\n"
		for _, pokemon := range cfg.userPokedex {
			s += fmt.Sprintf(" - %s\n", pokemon.Name)
		}
	}

	fmt.Println(s)
	return nil
}
