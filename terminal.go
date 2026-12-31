package doctor

import (
	"io"
	"os"
	"strings"
	"syscall"

	"golang.org/x/term"
)

type textSettings struct {
	width   int
	color   bool
	unicode bool
}

func (o Options) settings(w io.Writer) textSettings {
	settings := textSettings{
		width:   max(0, o.Width),
		color:   o.Color == Always,
		unicode: o.Unicode == Always,
	}
	autoStyle := o.Color == Auto || o.Unicode == Auto
	if settings.width > 0 && !autoStyle {
		return settings
	}

	file, ok := w.(syscall.Conn)
	if !ok {
		return settings
	}
	conn, err := file.SyscallConn()
	if err != nil {
		return settings
	}
	// Inspect the descriptor without changing the file's blocking mode.
	detected := settings
	if err := conn.Control(func(fd uintptr) {
		if !term.IsTerminal(int(fd)) {
			return
		}
		if settings.width == 0 {
			if width, _, err := term.GetSize(int(fd)); err == nil {
				detected.width = width
			}
		}
		if autoStyle {
			color, unicode := automaticStyle(terminalFeatures(fd))
			detected.color = settings.color || o.Color == Auto && color
			detected.unicode = settings.unicode || o.Unicode == Auto && unicode
		}
	}); err != nil {
		return settings
	}
	return detected
}

func automaticStyle(color, unicode bool) (bool, bool) {
	if strings.EqualFold(os.Getenv("TERM"), "dumb") {
		return false, false
	}
	return color && os.Getenv("NO_COLOR") == "", unicode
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
