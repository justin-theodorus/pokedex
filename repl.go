package main

import (
	"fmt"
	"os"
	"strings"
	"math/rand"
	"sort"
)


type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

type LocationAreasResponse struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type LocationAreaResponse struct {
    PokemonEncounters []struct {
        Pokemon struct {
            Name string `json:"name"`
            URL  string `json:"url"`
        } `json:"pokemon"`
    } `json:"pokemon_encounters"`
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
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
			description: "Displays the next 20 locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the previous 20 locations",
			callback:    commandMapB,
		},
		"explore": {
			name:        "explore",
			description: "Explore a location area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Attempt to catch a pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect a caught pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Lists all caught pokemon",
			callback:    commandPokedex,
		},
	}
}

func cleanInput(text string) []string {
	text = strings.ToLower(text)
    return strings.Fields(text)

}

func commandExit(cfg *config, args ...string) error {
	fmt.Print("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, args ...string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("")
	commands := getCommands()
	for key, value := range commands {
		fmt.Printf("%s: %s\n", key, value.description)
	}
	return nil
}

func commandMap(cfg *config, args ...string) error {
    url := "https://pokeapi.co/api/v2/location-area/"
    if cfg.Next != nil {
        url = *cfg.Next
    }

    result, err := fetchLocationAreas(url, cfg.Cache)
    if err != nil {
        return err
    }

    cfg.Next = result.Next
    cfg.Previous = result.Previous

    for _, area := range result.Results {
        fmt.Println(area.Name)
    }
    return nil
}

func commandMapB(cfg *config, args ...string) error {
    if cfg.Previous == nil {
        fmt.Println("you're on the first page")
        return nil
    }

    result, err := fetchLocationAreas(*cfg.Previous, cfg.Cache)
    if err != nil {
        return err
    }

    cfg.Next = result.Next
    cfg.Previous = result.Previous

    for _, area := range result.Results {
        fmt.Println(area.Name)
    }
    return nil
}

func commandExplore(cfg *config, args ...string) error {
    if len(args) == 0 {
        return fmt.Errorf("please provide a location area name")
    }
    name := args[0]
    url := "https://pokeapi.co/api/v2/location-area/" + name

    result, err := fetchLocationArea(url, cfg.Cache)
    if err != nil {
        return err
    }

    fmt.Printf("Exploring %s...\n", name)
    fmt.Println("Found Pokemon:")
    for _, encounter := range result.PokemonEncounters {
        fmt.Println(" -", encounter.Pokemon.Name)
    }
    return nil
}

func commandCatch(cfg *config, args ...string) error {
    if len(args) == 0 {
        return fmt.Errorf("please provide a pokemon name")
    }
    name := args[0]
    url := "https://pokeapi.co/api/v2/pokemon/" + name

    pokemon, err := fetchPokemon(url, cfg.Cache)
    if err != nil {
        return err
    }

    fmt.Printf("Throwing a Pokeball at %s...\n", name)

    // higher base experience = harder to catch
    catchChance := 50 - (pokemon.BaseExperience / 10)
    if catchChance < 5 {
        catchChance = 5
    }

    if rand.Intn(100) < catchChance {
        fmt.Printf("%s was caught!\n", name)
        cfg.Pokedex[name] = pokemon
    } else {
        fmt.Printf("%s escaped!\n", name)
    }
    return nil
}

func commandInspect(cfg *config, args ...string) error {
    if len(args) == 0 {
        return fmt.Errorf("please provide a pokemon name")
    }
    name := args[0]

    pokemon, ok := cfg.Pokedex[name]
    if !ok {
        fmt.Println("you have not caught that pokemon")
        return nil
    }

    fmt.Printf("Name: %s\n", pokemon.Name)
    fmt.Printf("Height: %d\n", pokemon.Height)
    fmt.Printf("Weight: %d\n", pokemon.Weight)
    fmt.Println("Stats:")
    for _, s := range pokemon.Stats {
        fmt.Printf("  -%s: %d\n", s.Stat.Name, s.BaseStat)
    }
    fmt.Println("Types:")
    for _, t := range pokemon.Types {
        fmt.Printf("  - %s\n", t.Type.Name)
    }
    return nil
}

func commandPokedex(cfg *config, args ...string) error {
    if len(cfg.Pokedex) == 0 {
        fmt.Println("You haven't caught any pokemon yet!")
        return nil
    }
    fmt.Println("Your Pokedex:")
    names := []string{}
	for name := range cfg.Pokedex {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		fmt.Printf(" - %s\n", name)
	}
    return nil
}