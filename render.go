package doctor

import (
	"io"
	"strconv"
	"strings"

	"github.com/rivo/uniseg"
)

// Mode controls when text rendering uses a terminal feature.
type Mode uint8

const (
	// Auto enables a feature when the output terminal supports it.
	Auto Mode = iota
	// Always enables a feature for every writer.
	Always
	// Never disables a feature for every writer.
	Never
)

// Options controls text rendering. The zero value uses terminal defaults.
// Redirected output defaults to unwrapped text with plain ASCII status labels.
type Options struct {
	// Width sets the maximum line width in terminal cells. A nonpositive
	// width uses the detected terminal width when available. A grapheme
	// wider than the available space occupies its own line.
	Width int

	// Color controls ANSI color on status labels and bold text on headings.
	// Auto honors NO_COLOR when it has a nonempty value.
	Color Mode

	// Unicode controls the symbols alongside the status labels. It does
	// not change the report's text.
	Unicode Mode
}

const ansiBold = "1"

// Render writes d as text and returns any write error.
func (o Options) Render(w io.Writer, d *Report) error {
	settings := o.settings(w)
	r := textRenderer{width: settings.width}
	if d.title != "" {
		r.styledLine(d.title, settings.color, ansiBold)
	}

	labelColumn := 6
	if d.HasUnknowns() {
		labelColumn = len(statusLooks[unknown].label) + 2
	}
	if settings.unicode {
		labelColumn += 2
	}

	var section string
	counts := make(map[status]int)
	for i, f := range d.findings {
		finding := f.data
		if i == 0 || section != finding.Section {
			if r.output.Len() > 0 {
				r.output.WriteByte('\n')
			}
			section = finding.Section
			if section != "" {
				r.styledLine(section, settings.color, ansiBold)
			}
		}

		counts[finding.Status]++
		appearance := statusLooks[finding.Status]
		label := appearance.label
		if settings.unicode {
			label = appearance.symbol + " " + label
		}
		text := findingText(finding)
		if text == "" || r.width > 0 && r.width < labelColumn+8 {
			// Give the finding text the full width when the label would
			// otherwise leave too little room for a word.
			r.styledLine(label, settings.color, appearance.ansi)
			if text != "" {
				r.line("", "", text)
			}
			r.notes("", finding)
			continue
		}
		padding := strings.Repeat(" ", labelColumn-uniseg.StringWidth(label))
		indent := strings.Repeat(" ", labelColumn)
		r.line(paint(label, settings.color, appearance.ansi)+padding, indent, text)
		r.notes(indent, finding)
	}

	if r.output.Len() > 0 {
		r.output.WriteByte('\n')
	}
	r.line("", "", summary(counts))
	return writeString(w, r.output.String())
}

type statusLook struct {
	label  string
	symbol string
	ansi   string
}

var statusLooks = map[status]statusLook{
	pass:    {"PASS", "✓", "32"},
	warn:    {"WARN", "!", "33"},
	fail:    {"FAIL", "×", "31"},
	unknown: {"UNKNOWN", "?", "35"},
	skip:    {"SKIP", "–", "90"},
	info:    {"INFO", "ℹ", "36"},
}

func findingText(f findingData) string {
	switch {
	case f.Name == "":
		return f.Message
	case f.Message == "":
		return f.Name
	default:
		return f.Name + ": " + f.Message
	}
}

func summary(counts map[status]int) string {
	var parts []string
	for _, entry := range [...]struct {
		level status
		label string
	}{
		{pass, "passed"},
		{warn, "warning"},
		{fail, "failed"},
		{unknown, "unknown"},
		{skip, "skipped"},
		{info, "info"},
	} {
		n := counts[entry.level]
		if n == 0 {
			continue
		}
		label := entry.label
		if entry.level == warn && n > 1 {
			label = "warnings"
		}
		parts = append(parts, strconv.Itoa(n)+" "+label)
	}
	if len(parts) == 0 {
		return "Summary: no findings"
	}
	return "Summary: " + strings.Join(parts, ", ")
}

func paint(label string, color bool, ansi string) string {
	if color {
		return "\x1b[" + ansi + "m" + label + "\x1b[0m"
	}
	return label
}

type textRenderer struct {
	output strings.Builder
	width  int
}

func (r *textRenderer) notes(indent string, f findingData) {
	for _, detail := range f.Details {
		r.line(indent, indent, "Detail: "+detail)
	}
	for _, fix := range f.Fixes {
		r.line(indent, indent, "Fix: "+fix)
	}
}

func (r *textRenderer) styledLine(text string, color bool, ansi string) {
	for paragraph := range strings.SplitSeq(text, "\n") {
		for line := range wrapLine(paragraph, r.width) {
			if line != "" {
				r.output.WriteString(paint(line, color, ansi))
			}
			r.output.WriteByte('\n')
		}
	}
}

// first is the prefix on the first line. indent is its visible equivalent
// and is used on continuation lines.
func (r *textRenderer) line(first, indent, text string) {
	width := r.width
	if width > 0 {
		width -= len(indent)
	}
	prefix := first
	for paragraph := range strings.SplitSeq(text, "\n") {
		for line := range wrapLine(paragraph, width) {
			if line != "" || prefix != indent {
				r.output.WriteString(prefix)
			}
			r.output.WriteString(line)
			r.output.WriteByte('\n')
			prefix = indent
		}
	}
}
