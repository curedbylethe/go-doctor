// Package doctor collects diagnostic findings and renders them as text or JSON.
// Callers run checks, synchronize access to reports and choose exit codes.
// Use New to set a title, or use the zero value of Report for an empty,
// untitled report.
//
// Report.Render and the zero value of Options write text. On a terminal,
// they use its detected width and enable supported styling. Color includes
// bold headings and honors a nonempty NO_COLOR. Redirected output defaults
// to unwrapped text with ASCII status labels. Use Options to set the width,
// color or Unicode symbols explicitly.
//
// Report.WriteJSON writes an object with version, title and findings fields.
// Findings appear in insertion order, with an empty array for an empty report.
// Each finding includes a status, name and message. Version 1 uses the pass,
// warn, fail, skip and info statuses. A report containing an unknown status
// uses version 2, which adds unknown to the status list. The id and section
// fields and the details and fixes arrays appear when present. Use Finding.ID
// to set an identifier for JSON consumers. Terminal controls are stripped
// from report content before either format is written.
//
// Rendering, JSON output and Progress return writer errors, including
// io.ErrShortWrite when the writer accepts only part of the output and
// returns no error. Report.HasFailures reports whether a check failed.
// Report.HasUnknowns reports whether an attempted check was inconclusive.
package doctor
