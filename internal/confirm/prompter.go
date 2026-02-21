package confirm

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// Prompter handles mutation confirmation with --yes and --dry-run support.
type Prompter struct {
	yes    bool
	dryRun bool
	reader io.Reader
	writer io.Writer
}

// Option configures a Prompter.
type Option func(*Prompter)

// WithReader sets the input reader (default: os.Stdin).
func WithReader(r io.Reader) Option {
	return func(p *Prompter) {
		p.reader = r
	}
}

// WithWriter sets the output writer (default: os.Stderr).
func WithWriter(w io.Writer) Option {
	return func(p *Prompter) {
		p.writer = w
	}
}

// New creates a Prompter with the given flags and options.
func New(yes, dryRun bool, opts ...Option) *Prompter {
	p := &Prompter{
		yes:    yes,
		dryRun: dryRun,
		reader: os.Stdin,
		writer: os.Stderr,
	}

	for _, opt := range opts {
		opt(p)
	}

	return p
}

// Confirm displays the preview and asks for confirmation.
// Returns true if the operation should proceed.
//
// Behavior:
//   - DryRun=true: prints preview + "[dry-run] No changes made." → returns false
//   - Yes=true: prints preview → returns true (dry-run takes precedence)
//   - Default: prints preview + "Proceed? [y/N]" → reads input → returns true on y/yes
func (p *Prompter) Confirm(preview string) (bool, error) {
	fmt.Fprintln(p.writer, preview)

	if p.dryRun {
		fmt.Fprintln(p.writer, "[dry-run] No changes made.")

		return false, nil
	}

	if p.yes {
		return true, nil
	}

	fmt.Fprint(p.writer, "Proceed? [y/N] ")

	scanner := bufio.NewScanner(p.reader)
	if !scanner.Scan() {
		return false, nil
	}

	answer := strings.TrimSpace(strings.ToLower(scanner.Text()))

	return answer == "y" || answer == "yes", nil
}
