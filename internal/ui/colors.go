package ui

import "strings"

const (
	Reset  = "\033[0m"
	Bold   = "\033[1m"
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Blue   = "\033[34m"
	Purple = "\033[35m"
	Cyan   = "\033[36m"
	White  = "\033[37m"
)

var typeColorMap = map[string]string{
	"electric": "\033[38;2;255;220;0m",
	"fire":     "\033[38;2;255;100;30m",
	"water":    "\033[38;2;50;150;255m",
	"grass":    "\033[38;2;100;210;60m",
	"poison":   "\033[38;2;180;50;200m",
	"normal":   "\033[38;2;180;180;180m",
	"flying":   "\033[38;2;120;190;255m",
	"ice":      "\033[38;2;100;240;255m",
	"ground":   "\033[38;2;200;150;80m",
	"rock":     "\033[38;2;160;130;80m",
	"bug":      "\033[38;2;150;200;30m",
	"ghost":    "\033[38;2;130;80;220m",
	"dragon":   "\033[38;2;60;80;220m",
	"psychic":  "\033[38;2;255;50;150m",
	"fighting": "\033[38;2;200;60;30m",
	"dark":     "\033[38;2;120;80;50m",
	"steel":    "\033[38;2;150;180;200m",
	"fairy":    "\033[38;2;255;150;200m",
}

func TypeColor(nature string) string {
	if c, ok := typeColorMap[strings.ToLower(nature)]; ok {
		return c
	}
	return White
}
