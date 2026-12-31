---
title: Find a Go API operation
description: Look up report, finding, rendering, and progress operations.
---

Import `github.com/curedbylethe/go-doctor` and use the package name `doctor`.

`Finding.ID`, `Report.Unknown`, and `Report.HasUnknowns` require go-doctor v0.2.0 or a development revision that includes these methods.

| Task | Operation |
| --- | --- |
| Start a titled report | `doctor.New(title string) *doctor.Report`. The zero value of `doctor.Report` is an empty, untitled report. |
| Group subsequent findings | `d.Section(name string)`. Use an empty name to clear the section. |
| Record a result | `d.Pass(name, message string)`, `d.Warn(name, message string)`, `d.Fail(name, message string)`, `d.Unknown(name, message string)`, `d.Skip(name, message string)`, or `d.Info(name, message string)`. Each returns a `*doctor.Finding`. |
| Set a finding ID | `f.ID(id string)` sets the identifier for [JSON output](../json-format/#finding-object) and returns the same finding for chaining. |
| Add context or next steps | `f.Detail(text string)` and `f.Fix(text string)` append entries and return the same finding for chaining. |
| Check whether a check failed | `d.HasFailures() bool` is true if the report contains a finding recorded with `Fail`. |
| Check whether a result was inconclusive | `d.HasUnknowns() bool` is true if the report contains a finding recorded with `Unknown`. |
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
| `Unknown` | The CLI ran the check and could not determine the result. This makes `HasUnknowns()` true. |
| `Skip` | The CLI did not run the check. Give the reason in the message. |
| `Info` | You want to report context such as a detected version. |

The CLI decides how findings affect its exit code. [Text reports](../render-and-route-output/#choose-the-report-format) always show the status words. Add a fix when users can resolve a problem.

If a control socket query times out, record `Unknown`. If a listener check
requires a proxy address and the CLI has no address to query, record `Skip`.
After handling any report write error, a CLI can check `HasFailures()` and return
1 for a failed check, then check `HasUnknowns()` and return 3 for an inconclusive
check. Both methods can return true on a mixed report.

## Open the full reference

For method comments and executable examples, see the [Go API on pkg.go.dev](https://pkg.go.dev/github.com/curedbylethe/go-doctor). If pkg.go.dev has yet to index your revision, run these commands from a Go module that has go-doctor installed.

```sh
go doc github.com/curedbylethe/go-doctor
go doc github.com/curedbylethe/go-doctor.Options.Render
```
