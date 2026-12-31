---
title: Render a report and route progress
description: Set terminal width, color and Unicode symbols, and keep progress on its own stream.
---

## Choose the report format

`d.Render(w)` writes text to an `io.Writer`. Text is the default even when you redirect output. Call `d.WriteJSON(w)` explicitly to produce a [versioned JSON object](../json-format/#report-object).

`d.Render(w)` uses the zero value of `doctor.Options`. When a writer provides access to a terminal through `syscall.Conn`, rendering uses the detected width and enables supported styling. Redirects and buffers default to unwrapped text with plain ASCII status labels such as `PASS` and `FAIL`.

Text reports always include status words. Readers can identify each finding without relying on color or symbols. Use short messages to describe the result and fixes to give concrete next steps.

An inconclusive check appears as `UNKNOWN` and contributes to the `unknown`
count in the summary. On narrow terminals, the status label can wrap above the
finding text.

## Control width and styling

Pass an explicit width for predictable wrapping, or set either styling option independently.

| Field | Default | Explicit setting |
| --- | --- | --- |
| `Width` | Zero or a negative value uses the terminal width when available. | A positive value sets the width in terminal cells. A grapheme wider than the available width occupies its own line. |
| `Color` | `doctor.Auto` uses ANSI color for status labels and bold for headings when supported. | `doctor.Always` enables styling for any writer. `doctor.Never` disables it. |
| `Unicode` | `doctor.Auto` adds symbols beside status labels when supported. | `doctor.Always` adds the symbols for any writer. `doctor.Never` leaves the ASCII labels alone. |

In `Auto`, `TERM=dumb` disables both styling options. A nonempty `NO_COLOR` disables ANSI styling and leaves Unicode detection in place. On non-Windows terminals, ANSI styling also requires a nonempty `TERM`. For Unicode symbols, the renderer checks the first nonempty value of `LC_ALL`, `LC_CTYPE`, and `LANG`, in that order. The locale must specify a UTF-8 character set, as in `en_US.UTF-8`. On Windows, the renderer uses console capabilities. Explicit `Always` and `Never` settings take precedence over automatic detection.

Save this program as `main.go` in a scratch module with go-doctor installed and run `go run .`. It sets a width of 40 cells, enables Unicode symbols, and disables ANSI styling.

```go
package main

import (
	"fmt"
	"os"

	"github.com/curedbylethe/go-doctor"
)

func main() {
	d := doctor.New("Workspace check")
	d.Pass("Git", "Available")

	options := doctor.Options{Width: 40, Color: doctor.Never, Unicode: doctor.Always}
	if err := options.Render(os.Stdout, d); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}
```

```text
Workspace check

✓ PASS  Git: Available

Summary: 1 passed
```

## Route progress

`doctor.Progress(w, message)` immediately writes one plain line to the writer you choose. It strips terminal controls and replaces line breaks with spaces. Run this standalone program to see a progress line on stdout. When stdout carries a report, pass `os.Stderr` to `Progress`.

```go
package main

import (
	"fmt"
	"os"

	"github.com/curedbylethe/go-doctor"
)

func main() {
	if err := doctor.Progress(os.Stdout, "Checking access"); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}
```

```text
Checking access
```

`d.Render(w)`, `options.Render(w, d)`, `d.WriteJSON(w)`, and `doctor.Progress(w, message)` return errors. A short write without an error from the writer returns `io.ErrShortWrite`. Handle write errors before using `d.HasFailures()` or `d.HasUnknowns()` to choose an exit code.
