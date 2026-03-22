# Pokédex CLI

A command-line Pokédex built in Go. Explore the Pokémon world, catch Pokémon, and build your Pokédex — all from the terminal.

## Features

- Explore location areas from the PokéAPI
- Catch Pokémon with a randomized catch mechanic
- Inspect caught Pokémon for stats, types, height, and weight
- View all caught Pokémon in your Pokédex
- Built-in response caching for fast repeated lookups

## Installation

Requires [Go](https://go.dev/) 1.21 or later.

```bash
git clone https://github.com/your-username/pokedex
cd pokedex
go build -o pokedex .
```

## Usage

```bash
./pokedex
```

## Commands

| Command | Description | Example |
|---|---|---|
| `help` | Show available commands | `help` |
| `map` | Display the next 20 location areas | `map` |
| `mapb` | Display the previous 20 location areas | `mapb` |
| `explore <area>` | List Pokémon found in a location area | `explore pastoria-city-area` |
| `catch <pokemon>` | Attempt to catch a Pokémon | `catch pikachu` |
| `inspect <pokemon>` | View stats of a caught Pokémon | `inspect pikachu` |
| `pokedex` | List all caught Pokémon | `pokedex` |
| `exit` | Exit the Pokédex | `exit` |

## Example Session

```bash
Pokedex > map
canalave-city-area
eterna-city-area
pastoria-city-area
...

Pokedex > explore pastoria-city-area
Exploring pastoria-city-area...
Found Pokemon:
 - tentacool
 - tentacruel

Pokedex > catch tentacool
Throwing a Pokeball at tentacool...
tentacool was caught!

Pokedex > inspect tentacool
Name: tentacool
Height: 9
Weight: 455
Stats:
  -hp: 40
  -attack: 40
  -defense: 35
  -special-attack: 50
  -special-defense: 100
  -speed: 70
Types:
  - water
  - poison
```

## Project Structure

```
.
├── main.go           # Entry point and REPL loop
├── repl.go           # Command definitions and handlers
├── api.go            # PokeAPI fetch functions
└── internal/
    └── pokecache/
        ├── cache.go       # In-memory cache with TTL
        └── cache_test.go  # Cache tests
```

## Running Tests

```bash
go test ./...
```

## Data Source

All Pokémon data is sourced from [PokéAPI](https://pokeapi.co/).