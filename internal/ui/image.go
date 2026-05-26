package ui

import (
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"strings"
	"time"
)

const ImgW = 24

func toRGBA(c color.Color) color.RGBA {
	r, g, b, a := c.RGBA()
	return color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}
}

func blendAlpha(c, bg color.RGBA) color.RGBA {
	if c.A == 255 {
		return c
	}
	if c.A == 0 {
		return bg
	}
	a := float64(c.A) / 255.0
	return color.RGBA{
		R: uint8(float64(c.R)*a + float64(bg.R)*(1-a)),
		G: uint8(float64(c.G)*a + float64(bg.G)*(1-a)),
		B: uint8(float64(c.B)*a + float64(bg.B)*(1-a)),
		A: 255,
	}
}

func resizeNearest(img image.Image, w, h int) *image.RGBA {
	b := img.Bounds()
	sw, sh := b.Dx(), b.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			dst.Set(x, y, img.At(b.Min.X+x*sw/w, b.Min.Y+y*sh/h))
		}
	}
	return dst
}

func RenderImage(url string) []string {
	bgCol := color.RGBA{R: 20, G: 20, B: 20, A: 255}
	blank := make([]string, ImgW/2)
	for i := range blank {
		blank[i] = strings.Repeat(" ", ImgW)
	}

	if url == "" {
		return blank
	}

	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return blank
	}
	defer resp.Body.Close()

	img, _, err := image.Decode(resp.Body)
	if err != nil {
		return blank
	}

	b := img.Bounds()
	h := ImgW * b.Dy() / b.Dx()
	if h%2 != 0 {
		h++
	}

	resized := resizeNearest(img, ImgW, h)
	lines := make([]string, 0, h/2)

	for y := 0; y < h; y += 2 {
		var sb strings.Builder
		for x := range ImgW {
			top := blendAlpha(toRGBA(resized.At(x, y)), bgCol)
			bot := bgCol
			if y+1 < h {
				bot = blendAlpha(toRGBA(resized.At(x, y+1)), bgCol)
			}
			fmt.Fprintf(&sb, "\033[38;2;%d;%d;%dm\033[48;2;%d;%d;%dm▀",
				top.R, top.G, top.B,
				bot.R, bot.G, bot.B)
		}
		sb.WriteString(Reset)
		lines = append(lines, sb.String())
	}
	return lines
}
