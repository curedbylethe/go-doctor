package doctor

import (
	"iter"
	"strings"

	"github.com/rivo/uniseg"
)

func wrapLine(text string, width int) iter.Seq[string] {
	return func(yield func(string) bool) {
		if width <= 0 || text == "" {
			yield(text)
			return
		}
		for text != "" {
			cut := lineEnd(text, width)
			line := strings.TrimRight(text[:cut], " ")
			if !yield(line) {
				return
			}
			text = strings.TrimLeft(text[cut:], " ")
		}
	}
}

// lineEnd uses Unicode line break opportunities and allows breaks after path
// separators. If a token does not fit, it breaks at a grapheme boundary.
func lineEnd(text string, width int) int {
	var end, cells, lastBreak int
	state := -1
	for rest := text; rest != ""; {
		cluster, next, boundaries, newState := uniseg.StepString(rest, state)
		clusterWidth := boundaries >> uniseg.ShiftWidth
		if clusterWidth > width-cells {
			switch {
			case end == 0:
				return len(cluster)
			case cluster == " ":
				return end
			case lastBreak > 0:
				return lastBreak
			default:
				return end
			}
		}

		cells += clusterWidth
		end += len(cluster)
		// Keep hyphenated words and command-line flags together when
		// there is room on the next line.
		switch {
		case cluster == "/", cluster == "\\":
			lastBreak = end
		case cluster != "-" && boundaries&uniseg.MaskLine == uniseg.LineCanBreak:
			lastBreak = end
		}
		rest, state = next, newState
	}
	return len(text)
}
