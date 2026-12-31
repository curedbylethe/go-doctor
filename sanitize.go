package doctor

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// cleanText keeps printable text and normalizes line breaks to LF while
// removing terminal commands and their payloads.
func cleanText(text string) string {
	var output strings.Builder
	for len(text) > 0 {
		r, size := utf8.DecodeRuneInString(text)
		text = text[size:]
		switch {
		case r == '\x1b':
			text = consumeEscape(text)
		case r == '\u009b':
			text = consumeCSI(text)
		case r == '\u009d':
			text = consumeControlString(text, true)
		case r == '\u0090' || r == '\u0098' || r == '\u009e' || r == '\u009f':
			text = consumeControlString(text, false)
		case r == '\r':
			text = strings.TrimPrefix(text, "\n")
			fallthrough
		case r == '\n' || r == '\u0085' || r == '\u2028' || r == '\u2029':
			output.WriteByte('\n')
		case r == '\t':
			output.WriteByte(' ')
		case unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r):
			continue
		default:
			output.WriteRune(r)
		}
	}
	return output.String()
}

func consumeEscape(text string) string {
	if len(text) == 0 {
		return text
	}
	switch text[0] {
	case '[':
		return consumeCSI(text[1:])
	case ']':
		return consumeControlString(text[1:], true)
	case 'P', 'X', '^', '_':
		return consumeControlString(text[1:], false)
	}
	for len(text) > 0 && text[0] >= 0x20 && text[0] <= 0x2f {
		text = text[1:]
	}
	if len(text) > 0 && text[0] >= 0x30 && text[0] <= 0x7e {
		return text[1:]
	}
	return text
}

func consumeCSI(text string) string {
	for len(text) > 0 && text[0] >= 0x20 && text[0] <= 0x3f {
		text = text[1:]
	}
	if len(text) > 0 && text[0] >= 0x40 && text[0] <= 0x7e {
		return text[1:]
	}
	return text
}

func consumeControlString(text string, osc bool) string {
	for len(text) > 0 {
		r, size := utf8.DecodeRuneInString(text)
		switch {
		case r == '\r' || r == '\n' || r == '\u0085' || r == '\u2028' || r == '\u2029':
			return text
		case r == '\u009c' || r == '\a' && osc:
			return text[size:]
		case strings.HasPrefix(text, "\x1b\\"):
			return text[2:]
		}
		text = text[size:]
	}
	return text
}
