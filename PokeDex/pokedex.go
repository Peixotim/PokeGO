package pokedex

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
)

type Pokemon struct {
	ID       string
	Name     string
	Nature   string
	Height   float64
	ImageURL string
}

type Repository interface {
	Create(Pokemon) bool
	FindAll() []Pokemon
	FindByID(id string) *Pokemon
	FindByName(name string) *Pokemon
	Remove(id string) bool
}

type PokemonResponse struct {
	Sprites struct {
		FrontDefault string `json:"front_default"`
	} `json:"sprites"`
}

type Pokedex struct {
	pokemons []Pokemon
}

func (r *Pokedex) Create(pokemon Pokemon) bool {
	if r.ExistsByID(pokemon.ID) {
		return false
	}

	if strings.TrimSpace(pokemon.ImageURL) == "" {
		pokemon.ImageURL = SearchImageFromName(pokemon.Name)
	}
	
	r.pokemons = append(r.pokemons, pokemon)
	return true
}

func (r *Pokedex) FindAll() []Pokemon {
	return append([]Pokemon{}, r.pokemons...)
}

func (r *Pokedex) Remove(id string) bool {
	for idx, pokemon := range r.pokemons {
		if pokemon.ID == id {
			r.pokemons = append(r.pokemons[:idx], r.pokemons[idx+1:]...)
			return true
		}
	}
	return false
}

func (r *Pokedex) FindByID(id string) *Pokemon {
	for i := range r.pokemons {
		if r.pokemons[i].ID == id {
			return &r.pokemons[i]
		}
	}
	return nil
}

func (r *Pokedex) FindByName(name string) *Pokemon {
	for i := range r.pokemons {
		if strings.EqualFold(r.pokemons[i].Name, name) {
			return &r.pokemons[i]
		}
	}
	return nil
}

func (r *Pokedex) ExistsByID(id string) bool {
	for i := range r.pokemons {
		if r.pokemons[i].ID == id {
			return true
		}
	}


	return false
}

func SearchImageFromName(name string) string {
	baseUrl := "https://pokeapi.co/api/v2/pokemon/" + strings.ToLower(name)

	resp, err := http.Get(baseUrl)

	if err != nil {
		log.Fatalf("Error in request: %v", err)
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)

	if err != nil {
		log.Fatalf("Error reading response: %v", err)
	}

	var pokemon PokemonResponse

	err = json.Unmarshal(body, &pokemon)

	if err != nil {
		log.Fatalf("Error converting JSON: %v", err)
	}

	return string(pokemon.Sprites.FrontDefault)
}

