---
title: JSON report format
description: Read the version 1 JSON object and ordered findings.
---

Call `d.WriteJSON(w)` to write one JSON object followed by a newline. Send progress and diagnostic messages to a separate writer so a consumer can decode stdout directly.

## Report object

| Field | Type | Value |
| --- | --- | --- |
| `version` | number | `1` |
| `title` | string | The report title, or an empty string for an untitled report. |
| `findings` | array | Findings in insertion order. An empty report writes `[]`. |

## Finding object

| Field | Type | Value |
| --- | --- | --- |
| `section` | string | The section active when the finding was added. Omitted when empty. |
| `status` | string | `pass`, `warn`, `fail`, `skip`, or `info`. |
| `id` | string | The identifier set by `f.ID(id)`. Omitted when empty after sanitation. |
| `name` | string | The check name. |
| `message` | string | The result message. |
| `details` | array of strings | Supporting information in append order. Omitted when empty. |
| `fixes` | array of strings | Suggested actions in append order. Omitted when empty. |

Choose an ID that stays the same when you change a finding's name or section. Multiple findings may share an ID. Each call to `ID` replaces the previous value. Pass `""` to clear it.

Report content is stripped of terminal controls before rendering or JSON encoding. The decoded JSON strings are also free of those controls. Ordinary line breaks can still appear in decoded report text.

## Example

In a scratch module with a version of go-doctor that includes `Finding.ID`, save this program as `main.go` and run `go run .`.

```go
package main

import (
	"fmt"
	"os"

	"github.com/curedbylethe/go-doctor"
)

func main() {
	d := doctor.New("Access check")
	d.Section("Credentials")
	d.Fail("Session", "Expired").ID("auth.session").Fix("Sign in again")

	if err := d.WriteJSON(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}
```

```json
{"version":1,"title":"Access check","findings":[{"section":"Credentials","status":"fail","id":"auth.session","name":"Session","message":"Expired","fixes":["Sign in again"]}]}
```

See [how to test the JSON from your CLI](../test-a-doctor-command/#check-json-and-exit-codes) and [how the schema can evolve](../compatibility/#json-schema-versions).
