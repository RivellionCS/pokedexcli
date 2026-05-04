package api

import (
	"encoding/json"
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

func GetMapData(url string, cache *pokecache.Cache) PokeMap {
	body := []byte{}
	data, ok := cache.Get(url)
	if ok {
		body = data
	} else {
		res, err := http.Get(url)
		if err != nil {
			log.Fatal(err)
		}
		defer res.Body.Close()

		body, err = io.ReadAll(res.Body)
		if err != nil {
			log.Fatal(err)
		}
		if res.StatusCode > 299 {
			log.Fatalf("Response failed with status code: %d and \nbody: %s\n", res.StatusCode, body)
		}

		cache.Add(url, body)
	}

	mapList := PokeMap{}
	err := json.Unmarshal(body, &mapList)
	if err != nil {
		log.Fatal(err)
	}

	return mapList
}