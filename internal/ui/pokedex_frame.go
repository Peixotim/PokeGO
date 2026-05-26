package ui

import (
	"fmt"
	"strconv"
	"strings"

	pokedex "github.com/Peixotim/PokeGO/PokeDex"
)

const (
	dexRed     = "\033[38;2;220;30;30m"
	dexRedBold = "\033[1;38;2;220;30;30m"
	dexGrayDim = "\033[38;2;140;140;140m"
	dexBlueNav = "\033[38;2;30;144;255m"
	dexCyanNav = "\033[38;2;0;200;220m"
	dexYlwNav  = "\033[38;2;255;210;0m"
)


const (
	frameW = 66
	leftW  = 26
	rightW = 37
)

func dexBorder(inner string) string {
	return dexRedBold + inner + Reset
}

func dexContentRow(left, right string) string {
	return dexRedBold + "║" + Reset + left + dexGrayDim + "│" + Reset + right + dexRedBold + "║" + Reset
}

func PrintPokedexFrame(p *pokedex.Pokemon, imgLines []string, current, total int) {
	tc := TypeColor(p.Nature)

	fmt.Println(dexBorder("╔" + strings.Repeat("═", frameW-2) + "╗"))

	headerL := dexBlueNav + "  ●  " + Reset + dexYlwNav + "· ·" + Reset
	headerR := dexYlwNav + Bold + "  N A T I O N A L   D E X  " + Reset
	hPad := strings.Repeat(" ", frameW-2-visibleLen(headerL)-visibleLen(headerR))
	fmt.Println(dexRedBold + "║" + Reset + headerL + hPad + headerR + dexRedBold + "║" + Reset)


	fmt.Println(dexBorder("╠" + strings.Repeat("═", leftW) + "╤" + strings.Repeat("═", rightW) + "╣"))

	spriteRows := len(imgLines)
	topPad := 1
	btnRow := topPad + spriteRows
	leftTotal := btnRow + 1

	rightLines := buildInfoPanel(p, tc, rightW)
	rightTotal := len(rightLines)

	rows := max(leftTotal, rightTotal)

	for i := range rows {
		var leftCol string
		switch {
		case i < topPad:
			leftCol = strings.Repeat(" ", leftW)
		case i < topPad+spriteRows:
			leftCol = " " + imgLines[i-topPad] + strings.Repeat(" ", leftW-1-ImgW)
		case i == btnRow:
			btns := "  " + dexRed + "●" + Reset + "  " + dexBlueNav + "[◄]" + Reset + " " + dexGrayDim + "✛" + Reset + " " + dexBlueNav + "[►]" + Reset
			leftCol = padRight(btns, leftW)
		default:
			leftCol = strings.Repeat(" ", leftW)
		}

		var rightCol string
		if i < rightTotal {
			rightCol = rightLines[i]
		} else {
			rightCol = strings.Repeat(" ", rightW)
		}

		fmt.Println(dexContentRow(leftCol, rightCol))
	}

	fmt.Println(dexBorder("╠" + strings.Repeat("═", leftW) + "╧" + strings.Repeat("═", rightW) + "╣"))


	nav := fmt.Sprintf("  %s◄◄%s  %s%d / %d%s  %s►►%s   %s│%s  %s← →%s Navegar   %sQ%s Sair  ",
		dexBlueNav, Reset,
		dexYlwNav+Bold, current, total, Reset,
		dexBlueNav, Reset,
		dexGrayDim, Reset,
		dexCyanNav, Reset,
		dexCyanNav, Reset,
	)
	navPad := strings.Repeat(" ", max(0, frameW-2-visibleLen(nav)))
	fmt.Println(dexRedBold + "║" + Reset + nav + navPad + dexRedBold + "║" + Reset)


	fmt.Println(dexBorder("╚" + strings.Repeat("═", frameW-2) + "╝"))
}

func buildInfoPanel(p *pokedex.Pokemon, tc string, width int) []string {
	lines := []string{}

	add := func(s string) {
		lines = append(lines, padRight(" "+s, width))
	}
	blank := func() {
		lines = append(lines, strings.Repeat(" ", width))
	}

	blank()
	add(dexYlwNav + Bold + "#" + p.ID + Reset + "   " + Bold + strings.ToUpper(p.Name) + Reset)
	add(dexGrayDim + strings.Repeat("─", width-2) + Reset)
	add("Tipo    " + tc + "◆ " + Bold + strings.ToUpper(p.Nature) + Reset)
	add("Altura  " + strconv.FormatFloat(p.Height, 'f', 1, 64) + "m")
	blank()

	return lines
}
