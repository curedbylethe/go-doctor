---
title: go-doctor
description: Add a diagnostic report to a Go CLI.
---

Use the `doctor` package to collect check results and render them as text or JSON. Your CLI runs the checks, synchronizes access to reports, handles errors, and chooses exit codes.

Use Go 1.25.0 or newer. From your Go module, install the development version from `main`.

```sh
go get github.com/curedbylethe/go-doctor@main
```

- [Add a doctor command](./add-a-doctor-command/) to an existing CLI.
- [Render a report and route progress](./render-and-route-output/) for terminals, files, and scripts.
- [Test a doctor command](./test-a-doctor-command/) with a buffer and a fixed terminal width.
- [Read the JSON format](./json-format/) before consuming a report in automation.

The [Go API on pkg.go.dev](https://pkg.go.dev/github.com/curedbylethe/go-doctor) has signatures and executable examples.
