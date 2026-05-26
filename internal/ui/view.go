package ui

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	pokedex "github.com/Peixotim/PokeGO/PokeDex"
)

const boxInner = 28

var stdin = bufio.NewReader(os.Stdin)

func visibleLen(s string) int {
	inESC := false
	n := 0
	for _, r := range s {
		switch {
		case r == '\033':
			inESC = true
		case inESC && r == 'm':
			inESC = false
		case !inESC:
			n++
		}
	}
	return n
}

func padRight(s string, width int) string {
	pad := width - visibleLen(s)
	if pad <= 0 {
		return s
	}
	return s + strings.Repeat(" ", pad)
}

func ClearScreen() {
	fmt.Print("\033[2J\033[H")
}

func PrintBanner() {
	fmt.Println(Yellow + Bold + "╔══════════════════════════════════════════════╗" + Reset)
	fmt.Println(Yellow + Bold + "║" + Reset + Red + Bold + "        ██████╗  ██████╗ ██╗  ██╗███████╗      " + Reset + Yellow + Bold + "║" + Reset)
	fmt.Println(Yellow + Bold + "║" + Reset + Red + Bold + "        ██╔══██╗██╔═══██╗██║ ██╔╝██╔════╝      " + Reset + Yellow + Bold + "║" + Reset)
	fmt.Println(Yellow + Bold + "║" + Reset + Red + Bold + "        ██████╔╝██║   ██║█████╔╝ █████╗        " + Reset + Yellow + Bold + "║" + Reset)
	fmt.Println(Yellow + Bold + "║" + Reset + Red + Bold + "        ██╔═══╝ ██║   ██║██╔═██╗ ██╔══╝        " + Reset + Yellow + Bold + "║" + Reset)
	fmt.Println(Yellow + Bold + "║" + Reset + Red + Bold + "        ██║     ╚██████╔╝██║  ██╗███████╗      " + Reset + Yellow + Bold + "║" + Reset)
	fmt.Println(Yellow + Bold + "║" + Reset + Red + Bold + "        ╚═╝      ╚═════╝ ╚═╝  ╚═╝╚══════╝      " + Reset + Yellow + Bold + "║" + Reset)
	fmt.Println(Yellow + Bold + "║" + Reset + Cyan + "              D  E  X     C  L  I               " + Reset + Yellow + Bold + "║" + Reset)
	fmt.Println(Yellow + Bold + "╚══════════════════════════════════════════════╝" + Reset)
	fmt.Println()
}

func PrintMenu() {
	fmt.Println(Blue + Bold + "┌─────────────────────────────────┐" + Reset)
	fmt.Println(Blue + Bold + "│" + Reset + Bold + "           MENU PRINCIPAL        " + Reset + Blue + Bold + "│" + Reset)
	fmt.Println(Blue + Bold + "├─────────────────────────────────┤" + Reset)
	fmt.Println(Blue + Bold + "│" + Reset + Green + "  [1]" + Reset + "  Listar todos os Pokémons   " + Blue + Bold + "│" + Reset)
	fmt.Println(Blue + Bold + "│" + Reset + Green + "  [2]" + Reset + "  Buscar por ID              " + Blue + Bold + "│" + Reset)
	fmt.Println(Blue + Bold + "│" + Reset + Green + "  [3]" + Reset + "  Buscar por Nome            " + Blue + Bold + "│" + Reset)
	fmt.Println(Blue + Bold + "│" + Reset + Green + "  [4]" + Reset + "  Cadastrar Pokémon          " + Blue + Bold + "│" + Reset)
	fmt.Println(Blue + Bold + "│" + Reset + Red + "  [5]" + Reset + "  Remover Pokémon            " + Blue + Bold + "│" + Reset)
	fmt.Println(Blue + Bold + "│" + Reset + Purple + "  [0]" + Reset + "  Sair                       " + Blue + Bold + "│" + Reset)
	fmt.Println(Blue + Bold + "└─────────────────────────────────┘" + Reset)
}

func PrintSuccess(msg string) { fmt.Println(Green + Bold + "  ✔  " + Reset + msg) }
func PrintError(msg string)   { fmt.Println(Red+Bold+"  ✘  "+Reset+Red+msg+Reset) }
func PrintInfo(msg string)    { fmt.Println(Purple + "  ➜  " + Reset + msg) }

func Prompt(label string) string {
	fmt.Print(Yellow + "  → " + Reset + label + ": ")
	input, _ := stdin.ReadString('\n')
	return strings.TrimSpace(input)
}

func ReadMenuChoice() string {
	fmt.Print(Yellow + Bold + "  Escolha uma opção: " + Reset)
	input, _ := stdin.ReadString('\n')
	return strings.TrimSpace(input)
}

func WaitEnter() {
	fmt.Print(Purple + "  Pressione ENTER para continuar..." + Reset)
	stdin.ReadString('\n')
}

func PokemonCard(p *pokedex.Pokemon) []string {
	tc := TypeColor(p.Nature)

	border := Cyan + "╔" + strings.Repeat("═", boxInner+2) + "╗" + Reset
	sep := Cyan + "║ " + strings.Repeat("─", boxInner) + " ║" + Reset
	footer := Cyan + "╚" + strings.Repeat("═", boxInner+2) + "╝" + Reset

	row := func(content string) string {
		return Cyan + "║ " + Reset + padRight(content, boxInner) + Cyan + " ║" + Reset
	}

	idName := Yellow + Bold + "#" + padRight(p.ID, 5) + Reset + Bold + strings.ToUpper(p.Name) + Reset
	typeLine := "Tipo   " + tc + Bold + strings.ToUpper(p.Nature) + Reset
	heightLine := "Alt    " + strconv.FormatFloat(p.Height, 'f', 1, 64) + "m"

	return []string{border, row(idName), sep, row(typeLine), row(heightLine), footer}
}

func PrintPokemonWithImage(p *pokedex.Pokemon, imgLines []string) {
	card := PokemonCard(p)

	imgTotal := len(imgLines)
	cardTotal := len(card)
	total := max(imgTotal, cardTotal)

	imgOffset := (total - imgTotal) / 2
	cardOffset := (total - cardTotal) / 2

	blank := strings.Repeat(" ", ImgW)
	for i := range total {
		imgIdx := i - imgOffset
		if imgIdx >= 0 && imgIdx < imgTotal {
			fmt.Print("  " + imgLines[imgIdx] + "  ")
		} else {
			fmt.Print("  " + blank + "  ")
		}

		cardIdx := i - cardOffset
		if cardIdx >= 0 && cardIdx < cardTotal {
			fmt.Println(card[cardIdx])
		} else {
			fmt.Println()
		}
	}
	fmt.Println()
}
