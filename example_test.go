package doctor_test

import (
	"fmt"
	"os"

	"github.com/curedbylethe/go-doctor"
)

func ExampleReport_Render() {
	d := doctor.New("Workspace checks")
	d.Section("Tools")
	d.Pass("Git", "Available")
	d.Warn("Cache", "Directory is missing").Fix("Run mkdir -p .cache")

	if err := d.Render(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}

	// Output:
	// Workspace checks
	//
	// Tools
	// PASS  Git: Available
	// WARN  Cache: Directory is missing
	//       Fix: Run mkdir -p .cache
	//
	// Summary: 1 passed, 1 warning
}

func ExampleReport_WriteJSON() {
	d := doctor.New("Access check")
	d.Section("Credentials")
	d.Fail("Session", "Expired").ID("auth.session").Fix("Sign in again")

	if err := d.WriteJSON(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	fmt.Println("Has failures?", d.HasFailures())

	// Output:
	// {"version":1,"title":"Access check","findings":[{"section":"Credentials","status":"fail","id":"auth.session","name":"Session","message":"Expired","fixes":["Sign in again"]}]}
	// Has failures? true
}

func ExampleOptions_Render() {
	d := doctor.New("Workspace check")
	d.Pass("Git", "Available")

	options := doctor.Options{Width: 40, Color: doctor.Never, Unicode: doctor.Always}
	if err := options.Render(os.Stdout, d); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}

	// Output:
	// Workspace check
	//
	// ✓ PASS  Git: Available
	//
	// Summary: 1 passed
}

func ExampleProgress() {
	if err := doctor.Progress(os.Stdout, "Checking access"); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}

	// Output:
	// Checking access
}
