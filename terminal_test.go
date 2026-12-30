package doctor

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

func TestRenderPreservesPipeWriteDeadline(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		reader.Close()
		writer.Close()
	})

	d := New(strings.Repeat("x", 4<<20))
	if err := writer.SetWriteDeadline(time.Now().Add(250 * time.Millisecond)); err != nil {
		if errors.Is(err, os.ErrNoDeadline) {
			t.Skip("pipe write deadlines are unavailable")
		}
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- d.Render(writer) }()

	select {
	case err := <-done:
		if !errors.Is(err, os.ErrDeadlineExceeded) {
			t.Fatalf("Render error = %v, want %v", err, os.ErrDeadlineExceeded)
		}
	case <-time.After(2 * time.Second):
		// Closing the unread end releases a write stuck in the syscall.
		reader.Close()
		select {
		case <-done:
			t.Fatal("Render stayed blocked past the pipe write deadline")
		case <-time.After(2 * time.Second):
			t.Fatal("Render stayed blocked after closing the pipe reader")
		}
	}
}

func TestAutomaticTerminalStyle(t *testing.T) {
	for _, tc := range []struct {
		name, term, noColor    string
		color, unicode         bool
		wantColor, wantUnicode bool
	}{
		{"both supported", "xterm", "", true, true, true, true},
		{"color only", "xterm", "", true, false, true, false},
		{"Unicode only", "xterm", "", false, true, false, true},
		{"NO_COLOR", "xterm", "1", true, true, false, true},
		{"dumb terminal", "DuMb", "", true, true, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TERM", tc.term)
			t.Setenv("NO_COLOR", tc.noColor)
			color, unicode := automaticStyle(tc.color, tc.unicode)
			if color != tc.wantColor || unicode != tc.wantUnicode {
				t.Errorf("color = %t, Unicode = %t, want %t, %t", color, unicode, tc.wantColor, tc.wantUnicode)
			}
		})
	}
}
