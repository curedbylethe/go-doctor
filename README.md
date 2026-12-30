# go-doctor

go-doctor is a Go library for adding a `doctor` command to a CLI. Record the results of checks your CLI runs, then write a readable report for people or JSON for scripts.

## Try a report

Use Go 1.25.0 or newer. In your Go module, install the development version from `main`.

```sh
go get github.com/curedbylethe/go-doctor@main
```

To try the example in a fresh directory, run `go mod init example.com/workspace-check` before installing. Save this as `main.go`.

```go
package main

import (
	"fmt"
	"os"

	"github.com/curedbylethe/go-doctor"
)

func main() {
	d := doctor.New("Workspace checks")
	d.Section("Tools")
	d.Pass("Git", "Available")
	d.Warn("Cache", "Directory is missing").Fix("Run mkdir -p .cache")

	if err := d.Render(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}
```

The example records a pass and a warning. Run it with stdout redirected to see the default plain-text report.

```sh
go run . > report.txt
cat report.txt
```

```text
Workspace checks

Tools
PASS  Git: Available
WARN  Cache: Directory is missing
      Fix: Run mkdir -p .cache

Summary: 1 passed, 1 warning
```

## Next steps

- [Add a doctor command to an existing CLI](https://curedbylethe.github.io/go-doctor/add-a-doctor-command/)
- [Choose output and route progress](https://curedbylethe.github.io/go-doctor/render-and-route-output/)
- [Test a doctor command](https://curedbylethe.github.io/go-doctor/test-a-doctor-command/)
- [Read the Go API on pkg.go.dev](https://pkg.go.dev/github.com/curedbylethe/go-doctor)
