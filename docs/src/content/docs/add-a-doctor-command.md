---
title: Add a doctor command
description: Extend a Go CLI with an environment check and text or JSON output.
---

This example adds a `doctor` subcommand to a CLI that already handles `version`. The check looks for `config.toml` in the current directory and reports whether it is a regular file. In your existing CLI module, install go-doctor:

```sh
go get github.com/curedbylethe/go-doctor@v0.1.0
```

## Record findings

Start with `doctor.New(title string) *Report`. The zero value of `doctor.Report` also works as an untitled, empty report. Call `d.Section(name)` to label subsequent findings. Pass an empty name to clear the section.

Each of `d.Pass(name, message)`, `d.Warn(name, message)`, `d.Fail(name, message)`, `d.Skip(name, message)`, and `d.Info(name, message)` returns a `*doctor.Finding`. Chain `f.Detail(text)` to append supporting information and `f.Fix(text)` to append a suggested action. Repeated calls append entries in call order.

## Wire the command

Save this complete example as `main.go` in a scratch module, or adapt the `doctor` case and `runDoctor` to your own CLI.

To create the scratch module, open a new directory, initialize a module, and install go-doctor:

```sh
mkdir workspace
cd workspace
go mod init example.com/workspace
go get github.com/curedbylethe/go-doctor@v0.1.0
```

This CLI defaults to text, sends progress and errors to stderr, and chooses exit code 1 for failed checks or write errors. A warning, skip, or informational finding alone leaves `d.HasFailures()` false.

```go
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/curedbylethe/go-doctor"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		switch args[0] {
		case "version":
			if _, err := fmt.Fprintln(stdout, "workspace 0.1.0"); err != nil {
				fmt.Fprintln(stderr, err)
				return 1
			}
			return 0
		case "doctor":
			return runDoctor(args[1:], stdout, stderr)
		}
	}
	fmt.Fprintln(stderr, "Usage: workspace version | doctor [-json]")
	return 2
}

func runDoctor(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("doctor", flag.ContinueOnError)
	flags.SetOutput(stderr)
	jsonOutput := flags.Bool("json", false, "write the report as JSON")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintln(stderr, "Usage: workspace doctor [-json]")
		return 2
	}

	if err := doctor.Progress(stderr, "Checking configuration"); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	d := doctor.New("Workspace checks")
	d.Section("Configuration")
	info, err := os.Stat("config.toml")
	switch {
	case errors.Is(err, os.ErrNotExist):
		d.Fail("Config file", "Missing").Fix("Create config.toml")
	case err != nil:
		d.Fail("Config file", "Unable to inspect").Detail(err.Error())
	case !info.Mode().IsRegular():
		d.Fail("Config file", "Expected a regular file").
			Fix("Use a regular file at config.toml")
	default:
		d.Pass("Config file", "Found")
	}

	writeReport := d.Render
	if *jsonOutput {
		writeReport = d.WriteJSON
	}
	if err := writeReport(stdout); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if d.HasFailures() {
		return 1
	}
	return 0
}
```

## Run the command

In the scratch module, build the CLI and create the file the check expects.

```sh
go build -o workspace .
touch config.toml
./workspace doctor > report.txt
cat report.txt
```

The progress line `Checking configuration` appears on stderr. The report file contains this output.

```text
Workspace checks

Configuration
PASS  Config file: Found

Summary: 1 passed
```

Use `./workspace doctor -json > report.json` to write the same findings as JSON. In the scratch module, remove the fixture with `rm config.toml` and rerun either format to see a failed finding and exit code 1.

To use `Finding.ID`, `Report.Unknown`, or `Report.HasUnknowns`, install go-doctor v0.2.0 or a development revision that includes these methods. See [how to record an inconclusive result and choose an exit code](../go-api/#choose-a-status).

Paste the [example test](../test-a-doctor-command/#check-redirected-text) into the same module to check redirected output. Use [a fixed width or a separate progress writer](../render-and-route-output/) when integrating with an existing output pipeline.
