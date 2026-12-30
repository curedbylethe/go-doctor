package doctor

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestWrapLine(t *testing.T) {
	for _, tc := range []struct {
		name, input string
		width       int
		want        []string
	}{
		{"words", "one two three", 9, []string{"one two", "three"}},
		{"space at edge", "one two three", 7, []string{"one two", "three"}},
		{"command flag", "Fix: Run mkdir -p .cache", 16, []string{"Fix: Run mkdir", "-p .cache"}},
		{"Unix path", "/repo/checks/status", 9, []string{"/repo/", "checks/", "status"}},
		{"Windows path", `C:\repo\bin\check.exe`, 10, []string{`C:\repo\`, `bin\`, "check.exe"}},
		{"emoji", "👩🏽‍💻👨‍👩‍👧‍👦🇮🇷", 2, []string{"👩🏽‍💻", "👨‍👩‍👧‍👦", "🇮🇷"}},
		{"oversize cluster", "👩🏽‍💻a", 1, []string{"👩🏽‍💻", "a"}},
		{"combining marks", "e\u0301e\u0301", 1, []string{"e\u0301", "e\u0301"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := slices.Collect(wrapLine(tc.input, tc.width)); !slices.Equal(got, tc.want) {
				t.Fatalf("wrapped = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestNarrowReport(t *testing.T) {
	d := New("Workspace")
	d.Section("Tools")
	d.Fail("Git", "Could not read the configuration").
		Detail("Looked in /repo/config\n\nThe file is missing").
		Fix("Run the setup command")
	d.Skip("Registry", "Offline")
	for _, width := range []int{1, 2, 8, 14, 16, 40} {
		var out strings.Builder
		if err := (Options{Width: width, Unicode: Always, Color: Never}).Render(&out, d); err != nil {
			t.Fatal(err)
		}
		for line := range strings.SplitSeq(out.String(), "\n") {
			if cells := utf8.RuneCountInString(line); cells > width {
				t.Errorf("width %d produced line %q of width %d", width, line, cells)
			}
		}
		if width == 40 {
			const want = "Workspace\n\nTools\n× FAIL  Git: Could not read the\n" +
				"        configuration\n        Detail: Looked in /repo/config\n\n" +
				"        The file is missing\n        Fix: Run the setup command\n" +
				"– SKIP  Registry: Offline\n\nSummary: 1 fail, 1 skip\n"
			if out.String() != want {
				t.Errorf("40-column render = %q, want %q", out.String(), want)
			}
		}
	}
}

func TestExplicitModes(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	t.Setenv("TERM", "dumb")
	d := New("")
	d.Pass("Git", "Available")
	for _, tc := range []struct {
		options Options
		want    string
	}{
		{Options{}, "PASS  Git: Available"},
		{Options{Color: Never, Unicode: Always}, "✓ PASS  Git: Available"},
		{Options{Color: Always, Unicode: Never}, "\x1b[32mPASS\x1b[0m  Git: Available"},
		{Options{Color: Always, Unicode: Always}, "\x1b[32m✓ PASS\x1b[0m  Git: Available"},
	} {
		var out strings.Builder
		if err := tc.options.Render(&out, d); err != nil {
			t.Fatal(err)
		}
		if want := tc.want + "\n\nSummary: 1 pass\n"; out.String() != want {
			t.Errorf("%+v output = %q, want %q", tc.options, out.String(), want)
		}
	}
}

func TestUTF8Locale(t *testing.T) {
	for _, tc := range []struct {
		all, ctype, lang string
		want             bool
	}{
		{"", "", "C.UTF-8", true},
		{"", "en_US.utf8", "C", true},
		{"fr_FR.UTF-8@euro", "C", "C", true},
		{"C", "en_US.UTF-8", "C.UTF-8", false},
		{"", "en_US.ISO8859-1", "en_US.UTF-8", false},
		{"", "", "", false},
		{"", "", "not-utf8", false},
	} {
		t.Setenv("LC_ALL", tc.all)
		t.Setenv("LC_CTYPE", tc.ctype)
		t.Setenv("LANG", tc.lang)
		if got := utf8Locale(); got != tc.want {
			t.Errorf("UTF-8 locale for %+v = %t", tc, got)
		}
	}
}
