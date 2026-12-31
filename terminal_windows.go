package doctor

import "syscall"

func terminalFeatures(fd uintptr) (color, unicode bool) {
	const (
		enableProcessedOutput           = 0x0001
		enableVirtualTerminalProcessing = 0x0004
		colorMode                       = enableProcessedOutput | enableVirtualTerminalProcessing
	)
	var mode uint32
	if err := syscall.GetConsoleMode(syscall.Handle(fd), &mode); err != nil {
		return false, false
	}
	// Go writes Unicode to console files. ANSI output depends on the
	// console's output mode.
	return mode&colorMode == colorMode, true
}
