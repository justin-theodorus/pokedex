package main

import (
	"github.com/justin-theodorus/pokedexcli/internal/pokecache"
	"fmt"
	"time"
	"github.com/chzyer/readline"
	"log"
)

type config struct {
	Next     *string
	Previous *string
	Cache    *pokecache.Cache
	Pokedex map[string]Pokemon
}


func main() {
	rl, err := readline.New("Pokedex > ")
	if err != nil {
		log.Fatal(err)
	}
	defer rl.Close()
	commands := getCommands()
	cfg := &config{
		Cache: pokecache.NewCache(5 * time.Minute),
		Pokedex: make(map[string]Pokemon),
	}
	for {
		input, err := rl.Readline()
		if err != nil {
			break
		}
		words := cleanInput(input)
		
		if len(words) == 0 {
			continue
		}

		commandName := words[0]
		args := words[1:]

		if cmd, exists := commands[commandName]; exists {
			if err := cmd.callback(cfg, args...); err != nil {
				fmt.Println("Error:", err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}

