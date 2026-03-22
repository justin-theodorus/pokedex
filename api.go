package main

import (
	"github.com/justin-theodorus/pokedexcli/internal/pokecache"
    "encoding/json"
    "io"
    "net/http"
)

type Pokemon struct {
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

func fetchLocationAreas(url string, cache *pokecache.Cache) (LocationAreasResponse, error) {
    // Check cache first
    if val, ok := cache.Get(url); ok {
        var result LocationAreasResponse
        if err := json.Unmarshal(val, &result); err != nil {
            return LocationAreasResponse{}, err
        }
        return result, nil
    }

    // Cache miss — make the real request
    resp, err := http.Get(url)
    if err != nil {
        return LocationAreasResponse{}, err
    }
    defer resp.Body.Close()

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return LocationAreasResponse{}, err
    }

    // Store in cache before returning
    cache.Add(url, body)

    var result LocationAreasResponse
    if err := json.Unmarshal(body, &result); err != nil {
        return LocationAreasResponse{}, err
    }
    return result, nil
}

func fetchLocationArea(url string, cache *pokecache.Cache) (LocationAreaResponse, error) {
    if val, ok := cache.Get(url); ok {
        var result LocationAreaResponse
        if err := json.Unmarshal(val, &result); err != nil {
            return LocationAreaResponse{}, err
        }
        return result, nil
    }

    resp, err := http.Get(url)
    if err != nil {
        return LocationAreaResponse{}, err
    }
    defer resp.Body.Close()

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return LocationAreaResponse{}, err
    }

    cache.Add(url, body)

    var result LocationAreaResponse
    if err := json.Unmarshal(body, &result); err != nil {
        return LocationAreaResponse{}, err
    }
    return result, nil
}

func fetchPokemon(url string, cache *pokecache.Cache) (Pokemon, error) {
    if val, ok := cache.Get(url); ok {
        var result Pokemon
        if err := json.Unmarshal(val, &result); err != nil {
            return Pokemon{}, err
        }
        return result, nil
    }

    resp, err := http.Get(url)
    if err != nil {
        return Pokemon{}, err
    }
    defer resp.Body.Close()

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return Pokemon{}, err
    }

    cache.Add(url, body)

    var result Pokemon
    if err := json.Unmarshal(body, &result); err != nil {
        return Pokemon{}, err
    }
    return result, nil
}