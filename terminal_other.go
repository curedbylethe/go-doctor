//go:build !windows

package doctor

import "os"

func terminalFeatures(_ uintptr) (color, unicode bool) {
	return os.Getenv("TERM") != "", utf8Locale()
}
