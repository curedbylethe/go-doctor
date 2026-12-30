---
title: Write your first report
description: Record Go CLI checks and render a diagnostic report.
---

Use the `doctor` package to show what passed, what failed, and how to fix a problem. Your CLI runs the checks, synchronizes access to reports, handles errors, and chooses exit codes.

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

```text
Workspace checks

Tools
PASS  Git: Available
WARN  Cache: Directory is missing
      Fix: Run mkdir -p .cache

Summary: 1 passed, 1 warning
```

## Next steps

- [Add a doctor command](./add-a-doctor-command/) to an existing CLI.
- [Render a report and route progress](./render-and-route-output/) for terminals, files, and scripts.
- [Test a doctor command](./test-a-doctor-command/) with a buffer and a fixed terminal width.
- [Find a Go API operation](./go-api/) when writing checks or rendering results.
- [Read the JSON format](./json-format/) before consuming a report in automation.
- [Check compatibility](./compatibility/) before upgrading or pinning a version.
