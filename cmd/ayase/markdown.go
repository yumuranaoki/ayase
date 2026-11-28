package main

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

func renderDescription(ctx context.Context, body string, width int) string {
	if strings.TrimSpace(body) == "" {
		return clean(body)
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "glow", "--style", "dark", "--width", strconv.Itoa(max(20, width)), "--pager=false", "--tui=false", "-")
	cmd.Stdin = strings.NewReader(body)
	output, err := cmd.Output()
	if err != nil {
		return clean(body)
	}
	rendered := strings.Trim(string(output), "\n")
	if strings.TrimSpace(clean(rendered)) == "" {
		return clean(body)
	}
	return rendered
}

type descriptionCell struct {
	x     int
	runes []rune
	style tcell.Style
}

func descriptionLines(body string, width int) [][]descriptionCell {
	styles := make(map[int]tcell.Style)
	style := tcell.StyleDefault
	plain := scanTerminalText(body, func(offset int, params string) {
		style = descriptionStyle(style, params)
		styles[offset] = style
	})
	style = tcell.StyleDefault
	lines := [][]descriptionCell{nil}
	x := 0
	graphemes := uniseg.NewGraphemes(plain)
	for graphemes.Next() {
		start, end := graphemes.Positions()
		if next, ok := styles[start]; ok {
			style = next
		}
		cells := graphemes.Width()
		if graphemes.Str() == "\n" || x > 0 && x+cells > width {
			lines = append(lines, nil)
			x = 0
		}
		if cells > 0 && cells <= width {
			line := len(lines) - 1
			lines[line] = append(lines[line], descriptionCell{x, graphemes.Runes(), style})
			x += cells
		}
		for offset := start + 1; offset < end; offset++ {
			if next, ok := styles[offset]; ok {
				style = next
			}
		}
	}
	return lines
}

func descriptionStyle(style tcell.Style, params string) tcell.Style {
	fields := strings.Split(params, ";")
	for i := 0; i < len(fields); i++ {
		if fields[i] == "" {
			fields[i] = "0"
		}
		code, err := strconv.Atoi(fields[i])
		if err != nil {
			return style
		}
		switch code {
		case 0:
			style = tcell.StyleDefault
		case 1, 2, 3, 4, 5, 7, 9:
			style = descriptionAttribute(style, code, true)
		case 22:
			style = style.Bold(false).Dim(false)
		case 23, 24, 25, 27, 29:
			style = descriptionAttribute(style, code-20, false)
		case 38, 48:
			color, consumed := descriptionColor(fields[i+1:])
			if consumed == 0 {
				return style
			}
			i += consumed
			if code == 38 {
				style = style.Foreground(color)
			} else {
				style = style.Background(color)
			}
		case 39:
			style = style.Foreground(tcell.ColorDefault)
		case 49:
			style = style.Background(tcell.ColorDefault)
		default:
			switch {
			case code >= 30 && code <= 37:
				style = style.Foreground(tcell.PaletteColor(code - 30))
			case code >= 40 && code <= 47:
				style = style.Background(tcell.PaletteColor(code - 40))
			case code >= 90 && code <= 97:
				style = style.Foreground(tcell.PaletteColor(code - 90 + 8))
			case code >= 100 && code <= 107:
				style = style.Background(tcell.PaletteColor(code - 100 + 8))
			}
		}
	}
	return style
}

func descriptionAttribute(style tcell.Style, code int, on bool) tcell.Style {
	switch code {
	case 1:
		return style.Bold(on)
	case 2:
		return style.Dim(on)
	case 3:
		return style.Italic(on)
	case 4:
		return style.Underline(on)
	case 5:
		return style.Blink(on)
	case 7:
		return style.Reverse(on)
	case 9:
		return style.StrikeThrough(on)
	}
	return style
}

func descriptionColor(fields []string) (tcell.Color, int) {
	var count int
	switch {
	case len(fields) >= 2 && fields[0] == "5":
		count = 1
	case len(fields) >= 4 && fields[0] == "2":
		count = 3
	default:
		return tcell.ColorDefault, 0
	}
	var values [3]int32
	for i, field := range fields[1 : 1+count] {
		value, err := strconv.ParseUint(field, 10, 8)
		if err != nil {
			return tcell.ColorDefault, 0
		}
		values[i] = int32(value)
	}
	if count == 1 {
		return tcell.PaletteColor(int(values[0])), 2
	}
	return tcell.NewRGBColor(values[0], values[1], values[2]), 4
}
