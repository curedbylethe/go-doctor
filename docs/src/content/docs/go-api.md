---
title: Find a Go API operation
description: Look up report, finding, rendering, and progress operations.
---

Import `github.com/curedbylethe/go-doctor` and use the package name `doctor`.

| Task | Operation |
| --- | --- |
| Start a titled report | `doctor.New(title string) *doctor.Report`. The zero value of `doctor.Report` is an empty, untitled report. |
| Group subsequent findings | `d.Section(name string)`. Use an empty name to clear the section. |
| Record a result | `d.Pass(name, message string)`, `d.Warn(name, message string)`, `d.Fail(name, message string)`, `d.Skip(name, message string)`, or `d.Info(name, message string)`. Each returns a `*doctor.Finding`. |
| Set a finding ID | `f.ID(id string)` sets the identifier for [JSON output](../json-format/#finding-object) and returns the same finding for chaining. |
| Add context or next steps | `f.Detail(text string)` and `f.Fix(text string)` append entries and return the same finding for chaining. |
| Check whether a check failed | `d.HasFailures() bool` is true if the report contains a finding recorded with `Fail`. |
| Write the default text report | `d.Render(w io.Writer) error`. |
| Choose text width, color, or symbols | `options.Render(w io.Writer, d *doctor.Report) error`. The zero value of `doctor.Options` behaves like `d.Render(w)`. |
| Write structured output | `d.WriteJSON(w io.Writer) error` writes one [JSON report](../json-format/). |
| Write a progress update | `doctor.Progress(w io.Writer, message string) error` immediately writes one plain line to the chosen writer. |

## Choose a status

| Method | Use it when |
| --- | --- |
| `Pass` | A check succeeded. |
| `Warn` | A condition deserves attention and the check can still proceed. |
| `Fail` | A required condition is unmet. This makes `HasFailures()` true. |
| `Skip` | The CLI did not run the check. Give the reason in the message. |
| `Info` | You want to report context such as a detected version. |

The CLI decides how findings affect its exit code. [Text reports](../render-and-route-output/#choose-the-report-format) always show the status words. Add a fix when users can resolve a problem.

## Open the full reference

For method comments and executable examples, see the [Go API on pkg.go.dev](https://pkg.go.dev/github.com/curedbylethe/go-doctor). If pkg.go.dev has yet to index your revision, run these commands from a Go module that has go-doctor installed.

```sh
go doc github.com/curedbylethe/go-doctor
go doc github.com/curedbylethe/go-doctor.Options.Render
```
