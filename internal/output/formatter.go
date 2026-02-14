package output

import "io"

// Formatter defines the interface for output formatting.
type Formatter interface {
	// Format writes the data to the writer in the formatter's format.
	Format(w io.Writer, data any) error
}

// NewFormatter creates a Formatter for the given format string.
func NewFormatter(format string) Formatter {
	switch format {
	case "json":
		return &JSONFormatter{}
	case "yaml":
		return &YAMLFormatter{}
	default:
		return &TableFormatter{}
	}
}
