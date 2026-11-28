package main

import (
	"strings"
	"unicode"
)

func clean(value string) string {
	return scanTerminalText(value, nil)
}

func scanTerminalText(value string, sgr func(offset int, params string)) string {
	// Skip terminal escape sequences, then remove remaining control characters.
	var result strings.Builder
	const (
		normal = iota
		escape
		csi
		controlString
		stringEscape
	)
	state := normal
	var params int
	for offset, char := range value {
		switch state {
		case normal:
			switch char {
			case 0x1b:
				state = escape
			case 0x9b:
				params = offset + 2
				state = csi
			case 0x90, 0x98, 0x9d, 0x9e, 0x9f:
				state = controlString
			case '\n':
				result.WriteRune(char)
			case '\t':
				result.WriteString("    ")
			default:
				if !unicode.IsControl(char) {
					result.WriteRune(char)
				}
			}
		case escape:
			switch char {
			case '[':
				params = offset + 1
				state = csi
			case ']', 'P', 'X', '^', '_':
				state = controlString
			default:
				if char >= 0x30 {
					state = normal
				}
			}
		case csi:
			if char >= 0x40 && char <= 0x7e {
				if char == 'm' && sgr != nil {
					sgr(result.Len(), value[params:offset])
				}
				state = normal
			}
		case controlString:
			switch char {
			case 0x07, 0x9c:
				state = normal
			case 0x1b:
				state = stringEscape
			}
		case stringEscape:
			state = controlString
			if char == '\\' {
				state = normal
			}
		}
	}
	return result.String()
}
