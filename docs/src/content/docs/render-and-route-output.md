---
title: Render a report and route progress
description: Set terminal width, color and Unicode symbols, and keep progress on its own stream.
---

## Choose the report format

`d.Render(w)` writes text to an `io.Writer`. Text is the default even when you redirect output. Call `d.WriteJSON(w)` explicitly to produce the [version 1 JSON object](../json-format/#report-object).

`d.Render(w)` uses the zero value of `doctor.Options`. When the writer exposes a terminal, rendering uses the detected width and enables supported styling. Redirects and buffers default to unwrapped text with plain ASCII status labels such as `PASS` and `FAIL`.

## Control width and styling

Pass an explicit width for predictable wrapping, or set either styling option independently.

| Field | Default | Explicit setting |
| --- | --- | --- |
| `Width` | Zero or a negative value uses the terminal width when available. | A positive value sets the width in terminal cells. A grapheme wider than the available width occupies its own line. |
| `Color` | `doctor.Auto` uses ANSI color for status labels and bold for headings when supported. A nonempty `NO_COLOR` disables color in this mode. | `doctor.Always` enables styling for any writer. `doctor.Never` disables it. |
| `Unicode` | `doctor.Auto` adds symbols beside status labels when supported. | `doctor.Always` adds the symbols for any writer. `doctor.Never` leaves the ASCII labels alone. |

This example uses a width of 40 cells, enables Unicode symbols, and disables ANSI styling.

```go
d := doctor.New("Workspace check")
d.Pass("Git", "Available")

options := doctor.Options{Width: 40, Color: doctor.Never, Unicode: doctor.Always}
if err := options.Render(os.Stdout, d); err != nil {
	fmt.Fprintln(os.Stderr, err)
}
```

```text
Workspace check

✓ PASS  Git: Available

Summary: 1 passed
```

## Route progress

`doctor.Progress(w, message)` immediately writes one plain line to the writer you choose. It strips terminal controls and replaces line breaks with spaces. Send progress to stderr when stdout carries the report.

```go
if err := doctor.Progress(os.Stderr, "Checking access"); err != nil {
	fmt.Fprintln(os.Stderr, err)
}
```

`d.Render(w)`, `options.Render(w, d)`, `d.WriteJSON(w)`, and `doctor.Progress(w, message)` return errors. A short write without an error from the writer returns `io.ErrShortWrite`. Check write errors separately from `d.HasFailures()`, which reports whether you recorded any finding with `Fail`.
