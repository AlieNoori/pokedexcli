package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/AlieNoori/pokedexcli/internal/pokecache"
)

type config struct {
	Next        string
	Previous    string
	cache       pokecache.Cache
	APIUrl      string
	commands    map[string]cliCommand
	userPokedex map[string]Pokemon
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, []string) error
}

func main() {
	cfg := &config{
		cache:       *pokecache.NewCache(time.Minute),
		APIUrl:      "https://pokeapi.co/api/v2",
		userPokedex: make(map[string]Pokemon),
		commands: map[string]cliCommand{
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
				description: "Displays the next 20 location areas in the Pokemon world",
				callback:    commandMap,
			},
			"mapb": {
				name:        "mapb",
				description: "Displays the previous 20 location areas in the Pokemon world",
				callback:    commandMapB,
			},
			"explore": {
				name:        "explore",
				description: "Displays the previous 20 location areas in the Pokemon world",
				callback:    commandExplore,
			},
			"catch": {
				name:        "catch",
				description: "Catching Pokemon adds them to the user's Pokedex",
				callback:    commandCatch,
			},
			"inspect": {
				name:        "inspect",
				description: "Prints the name, height, weight, stats and type(s) of the Pokemon",
				callback:    commandInspect,
			},
			"pokedex": {
				name:        "pokedex",
				description: "Prints list of all the names of the Pokemon the user has caught",
				callback:    commandPokedex,
			},
		},
	}
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break
		}

		inputs := cfg.cleanInput(scanner.Text())

		command := inputs[0]

		if len(inputs) == 0 || len(cfg.commands) == 0 {
			continue
		}

		cmd, ok := cfg.commands[command]
		if ok {
			err := cmd.callback(cfg, inputs[1:])
			if err != nil {
				log.Print(err)
			}
		}
	}
}
