package api

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/RivellionCS/pokedexcli/internal/pokecache"
)

type PokeMap struct {
	Count int `json:"count"`
	Next string `json:"next"`
	Previous string `json:"previous"`
	Results []struct {
		Name string `json:"name"`
		URL string `json:"url"`
	} `json:"results"`
}

type LocationData struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

type PokemonData struct {
	BaseExperience int `json:"base_experience"`
	Height    int `json:"height"`
	Name          string `json:"name"`
	Stats []struct {
		BaseStat int `json:"base_stat"`
		Effort   int `json:"effort"`
		Stat     struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"type"`
	} `json:"types"`
	Weight int `json:"weight"`
}

func GetMapData(url string, cache *pokecache.Cache) PokeMap {
	body, err := getRequest(url, cache)
	if err != nil {
		fmt.Println(err)
	}

	mapList := PokeMap{}
	err = json.Unmarshal(body, &mapList)
	if err != nil {
		log.Fatal(err)
	}

	return mapList
}

func GetLocationData(url string, cache *pokecache.Cache) LocationData {
	body, err := getRequest(url, cache)
	if err != nil {
		fmt.Println(err)
	}

	locationData := LocationData{}
	err = json.Unmarshal(body, &locationData)
	if err != nil {
		log.Fatal(err)
	}

	return locationData
}

func GetPokemonData(url string, cache *pokecache.Cache) PokemonData {
	body, err := getRequest(url, cache)
	if err != nil {
		fmt.Println(err)
	}

	pokemonData := PokemonData{}
	err = json.Unmarshal(body, &pokemonData)
	if err != nil {
		log.Fatal(err)
	}

	return pokemonData
}

func getRequest(url string, cache *pokecache.Cache) ([]byte, error) {
	body := []byte{}
	data, ok := cache.Get(url)
	if ok {
		body = data
	} else {
		res, err := http.Get(url)
		if err != nil {
			return nil, err
		}
		defer res.Body.Close()

		body, err = io.ReadAll(res.Body)
		if err != nil {
			return nil, err
		}
		if res.StatusCode > 299 {
			return nil, fmt.Errorf("Response failed with status code %d and \nbody: %s", res.StatusCode, body)
		}
		cache.Add(url, body)
	}
	return body, nil
}