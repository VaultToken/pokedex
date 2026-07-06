package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"errors"
	"math/rand"
)

const locationAreasURL = "https://pokeapi.co/api/v2/location-area?offset=0&?limit=20"
const locationAreaURL = "https://pokeapi.co/api/v2/location-area/"
const pokemonURL = "https://pokeapi.co/api/v2/pokemon/"

type locationAreasResponse struct {
    Count    int    `json:"count"`
    Next     string `json:"next"`
    Previous string `json:"previous"`
    Results  []struct {
        Name string `json:"name"`
        URL  string `json:"url"`
    } `json:"results"`
}

type locationAreaResponse struct {
    Encounters  []struct {
        Pokemon struct {
			Name string `json:"name"`
			Url string `json:"url"`
		} `json:pokemon`
    } `json:"pokemon_encounters"`
}

type pokemonResponse struct {
	Name string `json:"name"`
	Height int `json:"height"`
	Weight int `json:"weight"`
	Stats []struct {
		BaseStat int `json:"base_stat"`
		Stat struct {
			Name string `json:"name"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
	Exp int `json:"base_experience"`
}

func cleanInput(text string) []string {
	words := strings.Fields(text)
	for i := range words {
		words[i] = strings.ToLower(words[i])
	}
	return words
}

func commandExit(cfg *config, args []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, args []string) error {
	fmt.Println()
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for _, cmd := range getCommands() {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	fmt.Println()
	return nil
}

func commandCatch(cfg *config, args []string) error {
	if len(args) == 0 {
		return errors.New("please provide a pokemon to catch")
	}

	url := pokemonURL + args[0]

	var body []byte
	var err error

	cached, ok := cfg.cache.Get(url)
	if ok {
		fmt.Println("Using cached response")
		body = cached
	} else {
		fmt.Println("Making HTTP Request")

		resp, err := http.Get(url)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		body, err = io.ReadAll(resp.Body)
		if err != nil {
			return err
		}

		cfg.cache.Add(url, body)
	}

	pm := pokemonResponse{}

	err = json.Unmarshal(body, &pm)
	if err != nil {
		return err
	}

	//fmt.Println(pm)
	
	chance := 100 - pm.Exp
	if chance < 10 {
		chance = 10
	}

	roll := rand.Intn(100)

	fmt.Println("Throwing a Pokeball at", pm.Name + "...")

	if roll <= chance {
		cfg.pokedex[pm.Name] = pm
		fmt.Println(pm.Name, "was caught!")
	} else {
		fmt.Println(pm.Name, "escaped!")
	}

	return nil
}

func commandInspect(cfg *config, args []string) error {
	if len(args) == 0 {
		return errors.New("please provide a pokemon to inspect")
	}

	value, ok := cfg.pokedex[args[0]]
	if ok {
		fmt.Println("in pokedex")
		fmt.Println("Name:", value.Name)
		fmt.Println("Height:", value.Height)
		fmt.Println("Weight", value.Weight)
		fmt.Println("Stats:")
		for _, stat := range value.Stats {
			fmt.Printf("  -%v: %v\n", stat.Stat.Name, stat.BaseStat)
		}
		fmt.Println("Types:")
		for _, t := range value.Types {
			fmt.Printf("  - %v\n", t.Type.Name)
		}
	} else {
		fmt.Println("you have not caught that pokemon")
	}
	
	return nil
}

func commandPokedex(cfg *config, args []string) error {
	if len(cfg.pokedex) == 0 {
		fmt.Println("Pokedex is empty")
	}

	fmt.Println("Your Pokedex:")	
	for key, _ := range cfg.pokedex {
		fmt.Println(" -", key)
	}
	
	return nil
}

func commandExplore(cfg *config, args []string) error {
	if len(args) == 0 {
		return errors.New("please provide a location area")
	}

	for _, area := range args {
		fmt.Println(area)
	
		url := locationAreaURL + area

		var body []byte
		var err error

		cached, ok := cfg.cache.Get(url)
		if ok {
			fmt.Println("Using cached response")
			body = cached
		} else {
			fmt.Println("Making HTTP Request")

			resp, err := http.Get(url)
			if err != nil {
				return err
			}
			defer resp.Body.Close()

			body, err = io.ReadAll(resp.Body)
			if err != nil {
				return err
			}

			cfg.cache.Add(url, body)
		}

		la := locationAreaResponse{}

		err = json.Unmarshal(body, &la)
		if err != nil {
			return err
		}

		fmt.Printf("Exploring %v...\n", area)
		fmt.Println("Found Pokemon:")

		for _, encounter := range la.Encounters {
			fmt.Println("-", encounter.Pokemon.Name)
		}
	
	}

	return nil
}

func commandMap(cfg *config, args []string) error {
	url := locationAreasURL
	if cfg.next != nil {
		url = *cfg.next
	}

	var body []byte
	var err error

	cached, ok := cfg.cache.Get(url)
	if ok {
		fmt.Println("Using cached response")
		body = cached
	} else {
		fmt.Println("Making HTTP Request")

		resp, err := http.Get(url)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		body, err = io.ReadAll(resp.Body)
		if err != nil {
			return err
		}

		cfg.cache.Add(url, body)
	}

	lar := locationAreasResponse{}

	err = json.Unmarshal(body, &lar)
	if err != nil {
		return err
	}

	cfg.next = &lar.Next

	if lar.Previous == "" {
		cfg.previous = nil
	} else {
		cfg.previous = &lar.Previous
	}

	//fmt.Println(lar)

	for _, l := range lar.Results {
		fmt.Println(l.Name)
	}

	return nil
}

func commandMapb(cfg *config, args []string) error {
	if cfg.previous == nil || *cfg.previous == "" {
		return errors.New("no previous")
	}

	var body []byte
	var err error

	cached, ok := cfg.cache.Get(*cfg.previous)
	if ok {
		fmt.Println("Using cached response")
		body = cached
	} else {
		fmt.Println("Making HTTP Request")

		resp, err := http.Get(*cfg.previous)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		body, err = io.ReadAll(resp.Body)
		if err != nil {
			return err
		}

		cfg.cache.Add(*cfg.previous, body)
	}

	lar := locationAreasResponse{}

	err = json.Unmarshal(body, &lar)
	if err != nil {
		return err
	}

	cfg.next = &lar.Next

	if lar.Previous == "" {
		cfg.previous = nil
	} else {
		cfg.previous = &lar.Previous
	}

	//fmt.Println(lar)

	for _, l := range lar.Results {
		fmt.Println(l.Name)
	}

	return nil
}