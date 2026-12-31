# go-doctor

Give your Go CLI a `doctor` command that shows what failed and how to fix it.
Your CLI runs the checks. go-doctor turns the results into a terminal report
or versioned JSON for scripts.

![Workspace health report showing how to renew an expired AWS session and why the private registry check was skipped.](docs/assets/workspace.png)

<details>
<summary>View the plain-text report</summary>

```text
Workspace health

Local build
PASS  Go: 1.25.0 matches go.mod
WARN  Dependencies: go.mod is out of date
      Detail: Two indirect dependencies are unused
      Fix: Run go mod tidy

AWS access
INFO  Profile: staging
FAIL  SSO session: Expired
      Fix: Run aws sso login --profile staging
SKIP  Private registry: Requires an active SSO session

Summary: 1 passed, 1 warning, 1 failed, 1 skipped, 1 info
```

</details>

## Install

You need Go 1.25.0 or newer. Start in an existing module or run
`go mod init example.com/workspace-check` in an empty directory.

```sh
go get github.com/curedbylethe/go-doctor@v0.1.0
```

## Try the workspace report

Save this program as `main.go` in the new module and run `go run .`.
It uses fixed results, so it never inspects your workspace or contacts AWS.

```go
package main

import (
	"fmt"
	"os"

	"github.com/curedbylethe/go-doctor"
)

func main() {
	d := doctor.New("Workspace health")

	d.Section("Local build")
	d.Pass("Go", "1.25.0 matches go.mod")
	d.Warn("Dependencies", "go.mod is out of date").
		Detail("Two indirect dependencies are unused").
		Fix("Run go mod tidy")

	d.Section("AWS access")
	d.Info("Profile", "staging")
	d.Fail("SSO session", "Expired").
		Fix("Run aws sso login --profile staging")
	d.Skip("Private registry", "Requires an active SSO session")

	if err := d.Render(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
```

`Render` adds the summary automatically. The example exits successfully
if it writes the report, even though the session check failed. Use
`d.HasFailures()` to decide when your CLI should return a nonzero exit code.

## Choose where the report goes

Both `Render` and `WriteJSON` accept any `io.Writer`.

- **Terminal.** `Render` detects the terminal width and wraps text by Unicode
  display width. It adds color and symbols where supported. A nonempty
  `NO_COLOR` disables color and bold headings.
- **Files and pipes.** Run `go run . > report.txt` to get unwrapped text
  with plain status labels and no terminal styling.
- **Scripts.** Use `d.WriteJSON(os.Stdout)` for a version 1 JSON report.
  Send progress to stderr with `doctor.Progress(os.Stderr, message)` so
  scripts can read stdout directly.

## Documentation

- [Add a doctor command to an existing CLI](https://curedbylethe.github.io/go-doctor/add-a-doctor-command/)
- [Control wrapping, styling and progress output](https://curedbylethe.github.io/go-doctor/render-and-route-output/)
- [Go API reference](https://pkg.go.dev/github.com/curedbylethe/go-doctor)
- [JSON report format](https://curedbylethe.github.io/go-doctor/json-format/)

## License

[MIT](LICENSE)
