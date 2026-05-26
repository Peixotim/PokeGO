package ui

import (
	"os"
	"os/exec"
)

func SetRawMode() {
	cmd := exec.Command("stty", "cbreak", "-echo")
	cmd.Stdin = os.Stdin
	cmd.Run()
}

func RestoreMode() {
	cmd := exec.Command("stty", "cooked", "echo")
	cmd.Stdin = os.Stdin
	cmd.Run()
}

func ReadKey() string {
	b := make([]byte, 4)
	n, _ := os.Stdin.Read(b)
	if n == 0 {
		return ""
	}
	if b[0] == 27 && n >= 3 && b[1] == '[' {
		switch b[2] {
		case 'C':
			return "right"
		case 'D':
			return "left"
		case 'A':
			return "right"
		case 'B':
			return "left"
		}
	}
	switch b[0] {
	case 'q', 'Q':
		return "quit"
	case 'd', 'D', 'n', 'N':
		return "right"
	case 'a', 'A', 'p', 'P':
		return "left"
	}
	return ""
}
