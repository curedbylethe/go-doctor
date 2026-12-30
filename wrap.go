package doctor

import (
	"iter"

	"github.com/rivo/uniseg"
)

func wrapLine(text string, width int) iter.Seq[string] {
	return func(yield func(string) bool) {
		if width <= 0 || text == "" {
			yield(text)
			return
		}
		for text != "" {
			cut, contentEnd := lineEnd(text, width)
			if !yield(text[:contentEnd]) {
				return
			}
			text = text[cut:]
			for len(text) > 0 && text[0] == ' ' {
				cluster, rest, _, _ := uniseg.FirstGraphemeClusterInString(text, -1)
				if cluster != " " {
					break
				}
				text = rest
			}
		}
	}
}

// lineEnd uses Unicode line break opportunities and allows breaks after path
// separators. If a token does not fit, it breaks at a grapheme boundary.
// It returns the break offset and the offset before trailing space graphemes.
func lineEnd(text string, width int) (cut, contentEnd int) {
	var end, cells, lastBreak, lastBreakContentEnd int
	state := -1
	for rest := text; rest != ""; {
		cluster, next, boundaries, newState := uniseg.StepString(rest, state)
		clusterWidth := boundaries >> uniseg.ShiftWidth
		if clusterWidth > width-cells {
			switch {
			case end == 0:
				return len(cluster), len(cluster)
			case cluster == " ":
				return end, contentEnd
			case lastBreak > 0:
				return lastBreak, lastBreakContentEnd
			default:
				return end, contentEnd
			}
		}

		cells += clusterWidth
		end += len(cluster)
		if cluster != " " {
			contentEnd = end
		}
		// Keep hyphenated words and command-line flags together when
		// there is room on the next line.
		switch {
		case cluster == "/", cluster == "\\":
			lastBreak, lastBreakContentEnd = end, contentEnd
		case cluster != "-" && boundaries&uniseg.MaskLine == uniseg.LineCanBreak:
			lastBreak, lastBreakContentEnd = end, contentEnd
		}
		rest, state = next, newState
	}
	return end, contentEnd
}
