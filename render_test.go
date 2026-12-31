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
		ID("tools.git").
		Detail("Looked in /repo/config\n\nThe file is missing").
		Fix("Run the setup command")
	d.Unknown("Control socket", "Timed out")
	d.Skip("Registry", "Offline")
	for _, width := range []int{1, 2, 8, 9, 18, 19, 40} {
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
			const want = "Workspace\n\nTools\n× FAIL     Git: Could not read the\n" +
				"           configuration\n           Detail: Looked in /repo/\n           config\n\n" +
				"           The file is missing\n           Fix: Run the setup command\n" +
				"? UNKNOWN  Control socket: Timed out\n" +
				"– SKIP     Registry: Offline\n\nSummary: 1 failed, 1 unknown, 1 skipped\n"
			if out.String() != want {
				t.Errorf("40-column render = %q, want %q", out.String(), want)
			}
		}
	}
}

func TestExplicitModes(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	t.Setenv("TERM", "dumb")
	d := New("Workspace")
	d.Section("Tools")
	d.Pass("Git", "Available")
	d.Unknown("Control socket", "Timed out")
	const plainHeading = "Workspace\n\nTools\n"
	const boldHeading = "\x1b[1mWorkspace\x1b[0m\n\n\x1b[1mTools\x1b[0m\n"
	for _, tc := range []struct {
		options Options
		want    string
	}{
		{Options{}, plainHeading + "PASS     Git: Available\nUNKNOWN  Control socket: Timed out"},
		{Options{Color: Never, Unicode: Always}, plainHeading + "✓ PASS     Git: Available\n? UNKNOWN  Control socket: Timed out"},
		{Options{Color: Always, Unicode: Never}, boldHeading + "\x1b[32mPASS\x1b[0m     Git: Available\n\x1b[35mUNKNOWN\x1b[0m  Control socket: Timed out"},
		{Options{Color: Always, Unicode: Always}, boldHeading + "\x1b[32m✓ PASS\x1b[0m     Git: Available\n\x1b[35m? UNKNOWN\x1b[0m  Control socket: Timed out"},
	} {
		var out strings.Builder
		if err := tc.options.Render(&out, d); err != nil {
			t.Fatal(err)
		}
		if want := tc.want + "\n\nSummary: 1 passed, 1 unknown\n"; out.String() != want {
			t.Errorf("%+v output = %q, want %q", tc.options, out.String(), want)
		}
	}
}

func TestWrappedBoldHeading(t *testing.T) {
	d := New("Workspace checks\n\nTools")
	var out strings.Builder
	if err := (Options{Width: 12, Color: Always}).Render(&out, d); err != nil {
		t.Fatal(err)
	}
	const want = "\x1b[1mWorkspace\x1b[0m\n\x1b[1mchecks\x1b[0m\n\n\x1b[1mTools\x1b[0m\n" +
		"\nSummary: no\nfindings\n"
	if out.String() != want {
		t.Fatalf("wrapped report = %q, want %q", out.String(), want)
	}
}

func TestWrappedTitleGraphemes(t *testing.T) {
	for _, tc := range []struct {
		name, title, want string
		width             int
	}{
		{"wide and combining characters", "界界\ne\u0301e\u0301", "界\n界\ne\u0301e\u0301", 2},
		{"leading space with combining mark", "ab \u0301c", "ab\n \u0301c", 2},
		{"trailing space with prepend character", "\u0600  ", "\u0600 ", 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out strings.Builder
			if err := (Options{Width: tc.width, Color: Never}).Render(&out, New(tc.title)); err != nil {
				t.Fatal(err)
			}
			if title, _, _ := strings.Cut(out.String(), "\n\n"); title != tc.want {
				t.Fatalf("rendered title = %q, want %q", title, tc.want)
			}
		})
	}
}

func TestSummaryMultipleFindings(t *testing.T) {
	if got, want := summary(map[status]int{warn: 2, unknown: 2}), "Summary: 2 warnings, 2 unknown"; got != want {
		t.Fatalf("summary = %q, want %q", got, want)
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
