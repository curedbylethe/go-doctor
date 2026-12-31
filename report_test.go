package doctor_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/curedbylethe/go-doctor"
)

func TestReportJSON(t *testing.T) {
	d := doctor.New("Workspace")
	d.Section("Tools")
	git := d.Pass("Git", "Available")
	d.Warn("Cache", "Missing")
	d.Section("Credentials")
	d.Skip("Registry", "Offline")
	d.Section("")
	d.Info("Config", "Defaults active")
	if d.HasFailures() {
		t.Fatal("HasFailures reported a failure before any call to Fail")
	}
	d.Fail("Session", "Expired")
	if !d.HasFailures() {
		t.Fatal("HasFailures did not report the failed session")
	}
	if d.HasUnknowns() {
		t.Fatal("HasUnknowns reported an unknown without a call to Unknown")
	}
	if got := git.Detail("Version 2").Fix("Set PATH").Detail("Location known").Fix("Restart shell"); got != git {
		t.Fatal("chaining changed the finding handle")
	}

	const want = `{"version":1,"title":"Workspace","findings":[{"section":"Tools","status":"pass","name":"Git","message":"Available","details":["Version 2","Location known"],"fixes":["Set PATH","Restart shell"]},{"section":"Tools","status":"warn","name":"Cache","message":"Missing"},{"section":"Credentials","status":"skip","name":"Registry","message":"Offline"},{"status":"info","name":"Config","message":"Defaults active"},{"status":"fail","name":"Session","message":"Expired"}]}` + "\n"
	for range 2 {
		var got bytes.Buffer
		if err := d.WriteJSON(&got); err != nil {
			t.Fatal(err)
		}
		if got.String() != want {
			t.Fatalf("JSON = %s\nwant %s", got.String(), want)
		}
	}
}

func TestFindingID(t *testing.T) {
	d := doctor.New("Local health")
	d.Section("Network")
	listener := d.Warn("Loopback listener", "Unavailable")
	if got := listener.ID("old").ID("\x1b[31mproxy.listener\x1b[0m").Detail("Local proxy").Fix("Start the proxy"); got != listener {
		t.Fatal("chaining changed the finding handle")
	}
	d.Section("Browser")
	d.Warn("Browser proxy listener", "Unavailable").ID("proxy.listener")
	d.Pass("Config", "Found").ID("config").ID("")
	if d.HasFailures() {
		t.Fatal("HasFailures reported a failure for findings with IDs and no Fail")
	}

	var got bytes.Buffer
	if err := d.WriteJSON(&got); err != nil {
		t.Fatal(err)
	}
	const want = `{"version":1,"title":"Local health","findings":[` +
		`{"section":"Network","status":"warn","id":"proxy.listener","name":"Loopback listener","message":"Unavailable","details":["Local proxy"],"fixes":["Start the proxy"]},` +
		`{"section":"Browser","status":"warn","id":"proxy.listener","name":"Browser proxy listener","message":"Unavailable"},` +
		`{"section":"Browser","status":"pass","name":"Config","message":"Found"}]}` + "\n"
	if got.String() != want {
		t.Fatalf("JSON = %s\nwant %s", got.String(), want)
	}
}

func TestUnknownReportJSON(t *testing.T) {
	d := doctor.New("Local health")
	d.Section("Proxy")
	d.Unknown("Control socket", "Timed out waiting for status").
		ID("proxy.control").Detail("No reply from the proxy").Fix("Retry the query")
	if !d.HasUnknowns() || d.HasFailures() {
		t.Fatal("unknown finding should count as unknown only")
	}
	d.Skip("Listener", "Requires the proxy address")
	d.Fail("Config file", "Missing")
	if !d.HasUnknowns() || !d.HasFailures() {
		t.Fatal("mixed report should have both unknowns and failures")
	}

	var out bytes.Buffer
	if err := d.WriteJSON(&out); err != nil {
		t.Fatal(err)
	}
	const want = `{"version":2,"title":"Local health","findings":[{"section":"Proxy","status":"unknown","id":"proxy.control","name":"Control socket","message":"Timed out waiting for status","details":["No reply from the proxy"],"fixes":["Retry the query"]},{"section":"Proxy","status":"skip","name":"Listener","message":"Requires the proxy address"},{"section":"Proxy","status":"fail","name":"Config file","message":"Missing"}]}` + "\n"
	if got := out.String(); got != want {
		t.Fatalf("JSON = %s\nwant %s", got, want)
	}
}

func TestZeroReport(t *testing.T) {
	var d doctor.Report
	if d.HasFailures() {
		t.Fatal("empty report has failures")
	}
	if d.HasUnknowns() {
		t.Fatal("empty report has unknowns")
	}
	var out bytes.Buffer
	if err := d.WriteJSON(&out); err != nil {
		t.Fatal(err)
	}
	if want := "{\"version\":1,\"title\":\"\",\"findings\":[]}\n"; out.String() != want {
		t.Fatalf("JSON = %q, want %q", out.String(), want)
	}
	out.Reset()
	if err := d.Render(&out); err != nil {
		t.Fatal(err)
	}
	if want := "Summary: no findings\n"; out.String() != want {
		t.Fatalf("text = %q, want %q", out.String(), want)
	}
}

func TestControlsInReportsAndProgress(t *testing.T) {
	d := doctor.New("\x1b[31mWorkspace\x1b[0m")
	d.Section("\x1b]0;window title\aTools")
	d.Warn("\u009b2JGit", "Set\tPATH\r\nthen retry\rcheck\u0085access\x00\x7f").
		Detail("\x1b]8;;https://example.com\x1b\\Visible link\x1b]8;;\x1b\\").
		Fix("\u0090device payload\u009cSet \u202dPATH\u202c").
		Detail("\x1b(0ASCII\x1b(B").
		Detail("before\x1b_private payload\rafter")

	var out bytes.Buffer
	if err := d.WriteJSON(&out); err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		Title    string
		Findings []struct {
			Section, Name, Message string
			Details, Fixes         []string
		}
	}
	if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Title != "Workspace" || len(decoded.Findings) != 1 {
		t.Fatalf("decoded report = %+v", decoded)
	}
	f := decoded.Findings[0]
	if f.Section != "Tools" || f.Name != "Git" || f.Message != "Set PATH\nthen retry\ncheck\naccess" ||
		strings.Join(f.Details, "|") != "Visible link|ASCII|before\nafter" ||
		strings.Join(f.Fixes, "|") != "Set PATH" {
		t.Errorf("decoded finding = %+v", f)
	}

	out.Reset()
	if err := d.Render(&out); err != nil {
		t.Fatal(err)
	}
	want := "Workspace\n\nTools\nWARN  Git: Set PATH\n      then retry\n      check\n      access\n" +
		"      Detail: Visible link\n      Detail: ASCII\n      Detail: before\n      after\n" +
		"      Fix: Set PATH\n\nSummary: 1 warning\n"
	if out.String() != want {
		t.Errorf("text = %q, want %q", out.String(), want)
	}

	out.Reset()
	if err := doctor.Progress(&out, "\x1b[1mChecking\x1b[0m\raccess\u0085and\r\nwaiting\nfor\u2028a\u2029reply\x07"); err != nil {
		t.Fatal(err)
	}
	if want := "Checking access and waiting for a reply\n"; out.String() != want {
		t.Fatalf("progress = %q, want %q", out.String(), want)
	}

	for _, sep := range []string{"\r", "\n", "\r\n", "\u0085", "\u2028", "\u2029"} {
		r := doctor.New("T")
		r.Pass("N", "M").Detail("before\x1b_private payload" + sep + "after")
		out.Reset()
		if err := r.WriteJSON(&out); err != nil {
			t.Fatal(err)
		}
		var got struct {
			Findings []struct{ Details []string }
		}
		if err := json.Unmarshal(out.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if len(got.Findings) != 1 || len(got.Findings[0].Details) != 1 || got.Findings[0].Details[0] != "before\nafter" {
			t.Errorf("sep %q: decoded = %+v, want detail %q", sep, got, "before\nafter")
		}
		out.Reset()
		if err := doctor.Progress(&out, "before\x1b_private payload"+sep+"after"); err != nil {
			t.Fatal(err)
		}
		if want := "before after\n"; out.String() != want {
			t.Errorf("sep %q: progress = %q, want %q", sep, out.String(), want)
		}
	}
}

func TestMixedReportGolden(t *testing.T) {
	d := doctor.New("Workspace checks")
	d.Section("Tools")
	d.Pass("Git", "Available").Detail("Version 2.45")
	d.Warn("Cache", "Directory is missing").
		Detail("Checked /repo/.cache").
		Detail("Expected access for the current user").
		Fix("Run mkdir -p .cache").
		Fix("Run the setup command again")
	d.Section("Access")
	d.Fail("Session", "Expired").
		Detail("The saved session is no longer valid.\nRegistry access requires a current session.").
		Fix("Sign in again")
	d.Skip("Registry", "Waiting for a session")
	d.Info("Profile", "Using the default profile")

	var out bytes.Buffer
	if err := d.Render(&out); err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("testdata/mixed-report.golden")
	if err != nil {
		t.Fatal(err)
	}
	// A Windows checkout may use CRLF for the golden file.
	want = bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n"))
	if !bytes.Equal(out.Bytes(), want) {
		t.Fatalf("mixed report:\n%s\nwant:\n%s", out.Bytes(), want)
	}
}

func TestRedirectedReport(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("LC_ALL", "en_US.UTF-8")
	t.Setenv("NO_COLOR", "")
	d := doctor.New("Workspace")
	message := strings.Repeat("long diagnostic message ", 12) + "end"
	d.Warn("Cache", message).ID("workspace.cache")
	d.Section("Network")
	d.Unknown("Control socket", "Timed out waiting for status")
	d.Skip("Registry", "Offline")
	d.Section("")
	d.Info("Profile", "Default")

	file, err := os.CreateTemp(t.TempDir(), "report-*.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := d.Render(file); err != nil {
		t.Fatal(err)
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(file)
	if err != nil {
		t.Fatal(err)
	}
	want := "Workspace\n\nWARN     Cache: " + message +
		"\n\nNetwork\nUNKNOWN  Control socket: Timed out waiting for status\nSKIP     Registry: Offline\n" +
		"\nINFO     Profile: Default\n\nSummary: 1 warning, 1 unknown, 1 skipped, 1 info\n"
	if string(got) != want {
		t.Fatalf("redirected text = %q, want %q", got, want)
	}
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

func TestWriteErrors(t *testing.T) {
	d := doctor.New("Workspace")
	d.Warn("Cache", "Missing")
	diskErr := errors.New("disk full")
	operations := map[string]func(io.Writer) error{
		"render": d.Render,
		"options": func(w io.Writer) error {
			return (doctor.Options{Width: 40, Color: doctor.Always}).Render(w, d)
		},
		"JSON":     d.WriteJSON,
		"progress": func(w io.Writer) error { return doctor.Progress(w, "Checking cache") },
	}
	for name, op := range operations {
		t.Run(name, func(t *testing.T) {
			for _, tc := range []struct {
				name string
				n    int
				err  error
				want error
			}{
				{"short", 1, nil, io.ErrShortWrite},
				{"failed", 0, diskErr, diskErr},
				{"partial failure", 1, diskErr, diskErr},
			} {
				t.Run(tc.name, func(t *testing.T) {
					calls := 0
					w := writerFunc(func([]byte) (int, error) {
						calls++
						return tc.n, tc.err
					})
					if err := op(w); !errors.Is(err, tc.want) {
						t.Fatalf("error = %v, want %v", err, tc.want)
					}
					if calls != 1 {
						t.Fatalf("writer called %d times, want 1", calls)
					}
				})
			}
		})
	}
}
