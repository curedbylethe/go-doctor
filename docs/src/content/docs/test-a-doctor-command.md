---
title: Test a doctor command
description: Verify redirected text, narrow output, JSON, and the CLI exit code.
---

## Check redirected text

The [CLI recipe](../add-a-doctor-command/#wire-the-command) accepts writers and returns an exit code from `run`. Save this test as `main_test.go` next to the recipe and run `go test` in the same directory.

```go
package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestDoctorText(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("config.toml", nil, 0600); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	if code := run([]string{"doctor"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	for _, line := range []string{"PASS  Config file: Found\n", "Summary: 1 passed\n"} {
		if !strings.Contains(stdout.String(), line) {
			t.Errorf("stdout = %q, want line %q", stdout.String(), line)
		}
	}
	if got, want := stderr.String(), "Checking configuration\n"; got != want {
		t.Errorf("stderr = %q, want %q", got, want)
	}
}

func TestDoctorJSONMissingConfig(t *testing.T) {
	t.Chdir(t.TempDir())

	var stdout, stderr bytes.Buffer
	if code := run([]string{"doctor", "-json"}, &stdout, &stderr); code != 1 {
		t.Fatalf("exit code = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
	}
	if got, want := stderr.String(), "Checking configuration\n"; got != want {
		t.Errorf("stderr = %q, want %q", got, want)
	}
	var report struct {
		Findings []struct {
			Status  string `json:"status"`
			Name    string `json:"name"`
			Message string `json:"message"`
		} `json:"findings"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatalf("stdout = %q, decode JSON: %v", stdout.String(), err)
	}
	if len(report.Findings) != 1 {
		t.Fatalf("findings = %+v, want one failed finding", report.Findings)
	}
	if f := report.Findings[0]; f.Status != "fail" || f.Name != "Config file" || f.Message != "Missing" {
		t.Errorf("finding = %+v, want fail Config file Missing", f)
	}
}
```

For report-level tests, call `d.Render(&buf)`. A buffer gets the same default ASCII status labels and unwrapped text as a redirected file. Compare the output with an expected string or a golden file.

## Check a narrow layout

Set `Width` to a small positive value and set `Color` and `Unicode` to `doctor.Never` for repeatable output. Pass a long message, detail, or fix and check the line breaks and indentation. The [rendering options guide](../render-and-route-output/#control-width-and-styling) shows how to apply the options.

## Check JSON and exit codes

Run the command with `-json` and decode stdout using `encoding/json`. Check the [report object](../json-format/#report-object) and confirm that findings retain their insertion order. Test an empty report for `"findings":[]`. Include a message with an ANSI escape sequence and check its decoded value for the expected plain text. Check progress on stderr separately.

Run the recipe with the fixture absent and assert that it returns 1 and still writes the report. Try a writer that returns an error to check how the CLI reports output failures.

## Run the library examples

From a go-doctor checkout, run the Go tests and executable examples with your installed toolchain.

```sh
GOTOOLCHAIN=local go test ./...
```

The library supports Go 1.25.0 and newer. CI exercises Go 1.25.x, 1.26.x, and 1.27.x on Linux, macOS, and Windows.
