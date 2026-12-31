package doctor

import (
	"encoding/json"
	"io"
	"strings"
)

// Report holds diagnostic findings in the order they were added.
// The zero value is an empty report. Callers must synchronize concurrent access.
type Report struct {
	title    string
	section  string
	findings []*Finding
}

// Finding holds a diagnostic result and its supporting details and fixes.
// The handle returned by a report method remains valid as the report grows.
type Finding struct {
	data findingData
}

type status string

const (
	pass    status = "pass"
	warn    status = "warn"
	fail    status = "fail"
	unknown status = "unknown"
	skip    status = "skip"
	info    status = "info"
)

type findingData struct {
	Section string   `json:"section,omitempty"`
	Status  status   `json:"status"`
	ID      string   `json:"id,omitempty"`
	Name    string   `json:"name"`
	Message string   `json:"message"`
	Details []string `json:"details,omitempty"`
	Fixes   []string `json:"fixes,omitempty"`
}

// New returns an empty report with the given title.
func New(title string) *Report {
	return &Report{title: cleanText(title)}
}

// Section sets the section for subsequent findings. An empty name clears it.
func (d *Report) Section(name string) {
	d.section = cleanText(name)
}

// Pass records a successful check and returns its finding.
func (d *Report) Pass(name, message string) *Finding { return d.add(pass, name, message) }

// Warn records a warning and returns its finding.
func (d *Report) Warn(name, message string) *Finding { return d.add(warn, name, message) }

// Fail records a failed check and returns its finding.
func (d *Report) Fail(name, message string) *Finding { return d.add(fail, name, message) }

// Unknown records an attempted check that could not determine the result and
// returns its finding.
func (d *Report) Unknown(name, message string) *Finding { return d.add(unknown, name, message) }

// Skip records a check that did not run and returns its finding.
func (d *Report) Skip(name, message string) *Finding { return d.add(skip, name, message) }

// Info records an informational result and returns its finding.
func (d *Report) Info(name, message string) *Finding { return d.add(info, name, message) }

func (d *Report) add(level status, name, message string) *Finding {
	f := &Finding{data: findingData{
		Section: d.section, Status: level, Name: cleanText(name), Message: cleanText(message),
	}}
	d.findings = append(d.findings, f)
	return f
}

// ID sets the finding's optional JSON identifier and returns f for chaining.
// Each call replaces the previous ID. An empty string clears it. IDs use the
// same text sanitation as finding names. Callers choose stable IDs and manage
// duplicates.
func (f *Finding) ID(id string) *Finding {
	f.data.ID = cleanText(id)
	return f
}

// Detail appends supporting information and returns f for chaining.
func (f *Finding) Detail(text string) *Finding {
	f.data.Details = append(f.data.Details, cleanText(text))
	return f
}

// Fix appends a suggested action and returns f for chaining.
func (f *Finding) Fix(text string) *Finding {
	f.data.Fixes = append(f.data.Fixes, cleanText(text))
	return f
}

// HasFailures reports whether any finding was recorded with Fail.
func (d *Report) HasFailures() bool { return d.hasStatus(fail) }

// HasUnknowns reports whether any finding was recorded with Unknown.
func (d *Report) HasUnknowns() bool { return d.hasStatus(unknown) }

func (d *Report) hasStatus(level status) bool {
	for _, f := range d.findings {
		if f.data.Status == level {
			return true
		}
	}
	return false
}

// Render writes the report as text using the default Options.
func (d *Report) Render(w io.Writer) error {
	return (Options{}).Render(w, d)
}

// WriteJSON writes a JSON object followed by a newline. Reports containing
// an Unknown finding use version 2. All other reports use version 1.
// Findings, details and fixes retain insertion order. The findings array
// is always present, and empty IDs, sections, details and fixes are omitted.
func (d *Report) WriteJSON(w io.Writer) error {
	payload := struct {
		Version  int           `json:"version"`
		Title    string        `json:"title"`
		Findings []findingData `json:"findings"`
	}{Version: 1, Title: d.title, Findings: make([]findingData, len(d.findings))}
	for i, f := range d.findings {
		payload.Findings[i] = f.data
		if f.data.Status == unknown {
			payload.Version = 2
		}
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return writeString(w, string(data)+"\n")
}

// Progress writes one plain line immediately to w. Line breaks in message
// become spaces. Use a separate writer when stdout carries the report.
func Progress(w io.Writer, message string) error {
	return writeString(w, strings.ReplaceAll(cleanText(message), "\n", " ")+"\n")
}

func writeString(w io.Writer, text string) error {
	n, err := io.WriteString(w, text)
	if err == nil && n != len(text) {
		return io.ErrShortWrite
	}
	return err
}
