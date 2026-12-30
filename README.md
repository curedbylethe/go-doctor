# go-doctor

Show CLI users which checks failed and what to run next. Use the go-doctor library to collect the results of checks your Go CLI runs and write a text report for people or JSON for scripts.

```text
Workspace checks

Tools
PASS  Git: Available
WARN  Cache: Directory is missing
      Fix: Run mkdir -p .cache

Summary: 1 passed, 1 warning
```

## Try a report

Use Go 1.25.0 or newer. In a fresh directory, initialize a module and install the development version from `main`. In an existing module, run only the `go get` command.

```sh
go mod init example.com/workspace-check
go get github.com/curedbylethe/go-doctor@main
```

Save this as `main.go`. The example records a pass and a warning.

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

Redirect stdout to see the default plain-text report.

```sh
go run . > report.txt
cat report.txt
```

## Next steps

- [Browse the documentation](https://curedbylethe.github.io/go-doctor/)
- [Add a doctor command to an existing CLI](https://curedbylethe.github.io/go-doctor/add-a-doctor-command/)
- [Choose output and route progress](https://curedbylethe.github.io/go-doctor/render-and-route-output/)
- [Test a doctor command](https://curedbylethe.github.io/go-doctor/test-a-doctor-command/)
- [Read the Go API on pkg.go.dev](https://pkg.go.dev/github.com/curedbylethe/go-doctor)
