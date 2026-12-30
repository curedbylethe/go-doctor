package doctor

import (
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

type textSettings struct {
	width   int
	color   bool
	unicode bool
}

func (o Options) settings(w io.Writer) textSettings {
	width := max(0, o.Width)
	var color, unicode bool
	if file, ok := w.(interface{ Fd() uintptr }); ok {
		fd := file.Fd()
		if term.IsTerminal(int(fd)) {
			if width == 0 {
				width, _, _ = term.GetSize(int(fd))
			}
			if !strings.EqualFold(os.Getenv("TERM"), "dumb") {
				color, unicode = terminalFeatures(fd)
				color = color && os.Getenv("NO_COLOR") == ""
			}
		}
	}
	return textSettings{
		width:   width,
		color:   o.Color == Always || o.Color == Auto && color,
		unicode: o.Unicode == Always || o.Unicode == Auto && unicode,
	}
}

func utf8Locale() bool {
	for _, key := range [...]string{"LC_ALL", "LC_CTYPE", "LANG"} {
		if locale := os.Getenv(key); locale != "" {
			locale, _, _ = strings.Cut(strings.ToLower(locale), "@")
			if _, charset, ok := strings.Cut(locale, "."); ok {
				locale = charset
			}
			return locale == "utf-8" || locale == "utf8"
		}
	}
	return false
}
