package handler

import (
	"fmt"
	"strconv"

	pokedex "github.com/Peixotim/PokeGO/PokeDex"
	"github.com/Peixotim/PokeGO/internal/ui"
)

func ListAll(repo pokedex.Repository) {
	pokemons := repo.FindAll()
	fmt.Println()
	if len(pokemons) == 0 {
		ui.PrintInfo("Nenhum Pokémon cadastrado.")
		return
	}

	type result struct {
		idx   int
		lines []string
	}
	ch := make(chan result, len(pokemons))
	for i, p := range pokemons {
		go func(idx int, url string) {
			ch <- result{idx, ui.RenderImage(url)}
		}(i, p.ImageURL)
	}

	fmt.Print(ui.Cyan + "  ⟳ " + ui.Reset + "Carregando sprites...")
	imgCache := make([][]string, len(pokemons))
	for range pokemons {
		r := <-ch
		imgCache[r.idx] = r.lines
	}
	fmt.Print("\r\033[K")

	current := 0
	total := len(pokemons)

	ui.SetRawMode()
	defer ui.RestoreMode()

	for {
		ui.ClearScreen()
		ui.PrintPokedexFrame(&pokemons[current], imgCache[current], current+1, total)

		switch ui.ReadKey() {
		case "right":
			if current < total-1 {
				current++
			}
		case "left":
			if current > 0 {
				current--
			}
		case "quit":
			return
		}
	}
}

func FindById(repo pokedex.Repository) {
	fmt.Println()
	id := ui.Prompt("ID do Pokémon")
	pokemon := repo.FindByID(id)
	fmt.Println()
	if pokemon == nil {
		ui.PrintError(fmt.Sprintf("Nenhum Pokémon com ID '%s' encontrado.", id))
		return
	}
	ui.PrintSuccess("Pokémon encontrado!")
	fmt.Println()
	fmt.Print(ui.Cyan + "  ⟳ " + ui.Reset + "Carregando sprite...")
	imgLines := ui.RenderImage(pokemon.ImageURL)
	fmt.Print("\r\033[K")
	ui.PrintPokemonWithImage(pokemon, imgLines)
}

func FindByName(repo pokedex.Repository) {
	fmt.Println()
	name := ui.Prompt("Nome do Pokémon")
	pokemon := repo.FindByName(name)
	fmt.Println()
	if pokemon == nil {
		ui.PrintError(fmt.Sprintf("Nenhum Pokémon com nome '%s' encontrado.", name))
		return
	}
	ui.PrintSuccess("Pokémon encontrado!")
	fmt.Println()
	fmt.Print(ui.Cyan + "  ⟳ " + ui.Reset + "Carregando sprite...")
	imgLines := ui.RenderImage(pokemon.ImageURL)
	fmt.Print("\r\033[K")
	ui.PrintPokemonWithImage(pokemon, imgLines)
}

func Create(repo pokedex.Repository) {
	fmt.Println()
	id := ui.Prompt("ID")
	name := ui.Prompt("Nome")
	nature := ui.Prompt("Tipo (ex: Fire, Water, Electric)")
	heightStr := ui.Prompt("Altura em metros (ex: 0.4)")
	height, err := strconv.ParseFloat(heightStr, 64)
	if err != nil {
		ui.PrintError("Altura inválida.")
		return
	}
	imageURL := ui.Prompt("URL da imagem (Enter para pular)")

	ok := repo.Create(pokedex.Pokemon{ID: id, Name: name, Nature: nature, Height: height, ImageURL: imageURL})
	fmt.Println()
	if !ok {
		ui.PrintError(fmt.Sprintf("Já existe um Pokémon com ID '%s'.", id))
		return
	}
	ui.PrintSuccess(fmt.Sprintf("'%s' cadastrado na Pokédex!", name))
}

func Remove(repo pokedex.Repository) {
	fmt.Println()
	id := ui.Prompt("ID do Pokémon a remover")
	pokemon := repo.FindByID(id)
	if pokemon == nil {
		fmt.Println()
		ui.PrintError(fmt.Sprintf("Nenhum Pokémon com ID '%s' encontrado.", id))
		return
	}
	name := pokemon.Name
	repo.Remove(id)
	fmt.Println()
	ui.PrintSuccess(fmt.Sprintf("'%s' removido da Pokédex!", name))
}
