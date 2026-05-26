package main

import (
	"fmt"

	pokedex "github.com/Peixotim/PokeGO/PokeDex"
	"github.com/Peixotim/PokeGO/internal/handler"
	"github.com/Peixotim/PokeGO/internal/ui"
)

var starters = []pokedex.Pokemon{
	{ID: "1", Name: "Bulbasaur", Nature: "Grass", Height: 0.7, ImageURL: "https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/1.png"},
	{ID: "4", Name: "Charmander", Nature: "Fire", Height: 0.6, ImageURL: "https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/4.png"},
	{ID: "6", Name: "Charizard", Nature: "Fire", Height: 1.7, ImageURL: "https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/6.png"},
	{ID: "7", Name: "Squirtle", Nature: "Water", Height: 0.5, ImageURL: "https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/7.png"},
	{ID: "9", Name: "Blastoise", Nature: "Water", Height: 1.6, ImageURL: "https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/9.png"},
	{ID: "25", Name: "Pikachu", Nature: "Electric", Height: 0.4, ImageURL: "https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/25.png"},
	{ID: "26", Name: "Raichu", Nature: "Electric", Height: 0.8, ImageURL: "https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/26.png"},
	{ID: "39", Name: "Jigglypuff", Nature: "Normal", Height: 0.5, ImageURL: "https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/39.png"},
	{ID: "52", Name: "Meowth", Nature: "Normal", Height: 0.4, ImageURL: "https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/52.png"},
	{ID: "54", Name: "Psyduck", Nature: "Water", Height: 0.8, ImageURL: "https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/54.png"},
	{ID: "63", Name: "Abra", Nature: "Psychic", Height: 0.9, ImageURL: "https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/63.png"},
	{ID: "66", Name: "Machop", Nature: "Fighting", Height: 0.8, ImageURL: "https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/66.png"},
	{ID: "94", Name: "Gengar", Nature: "Ghost", Height: 1.5, ImageURL: "https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/94.png"},
	{ID: "116", Name: "Horsea", Nature: "Water", Height: 0.4, ImageURL: "https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/116.png"},
	{ID: "131", Name: "Lapras", Nature: "Water", Height: 2.5, ImageURL: "https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/131.png"},
	{ID: "133", Name: "Eevee", Nature: "Normal", Height: 0.3, ImageURL: "https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/133.png"},
	{ID: "143", Name: "Snorlax", Nature: "Normal", Height: 2.1, ImageURL: "https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/143.png"},
	{ID: "147", Name: "Dratini", Nature: "Dragon", Height: 1.8, ImageURL: "https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/147.png"},
	{ID: "150", Name: "Mewtwo", Nature: "Psychic", Height: 2.0, ImageURL: "https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/150.png"},
	{ID: "151", Name: "Mew", Nature: "Psychic", Height: 0.4, ImageURL: "https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/151.png"},
}

func main() {
	repo := &pokedex.Pokedex{}
	
	for _, p := range starters {
		repo.Create(p)
	}

	for {
		ui.ClearScreen()
		ui.PrintBanner()
		ui.PrintMenu()
		fmt.Println()
		choice := ui.ReadMenuChoice()
		fmt.Println()

		switch choice {
		case "1":
			handler.ListAll(repo)
		case "2":
			handler.FindById(repo)
		case "3":
			handler.FindByName(repo)
		case "4":
			handler.Create(repo)
		case "5":
			handler.Remove(repo)
		case "0":
			ui.ClearScreen()
			fmt.Println(ui.Yellow + ui.Bold + "  Até logo, Treinador! " + ui.Reset + "⚡")
			fmt.Println()
			return
		default:
			ui.PrintError("Opção inválida. Tente novamente.")
		}

		fmt.Println()
		ui.WaitEnter()
	}
}
