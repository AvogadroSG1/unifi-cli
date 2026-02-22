package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/cobra/doc"
)

func newDocsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "docs",
		Short: "Generate documentation",
	}

	cmd.AddCommand(newDocsManCmd())

	return cmd
}

func newDocsManCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "man",
		Short: "Generate man pages",
		Long: `Generate man pages for all commands.

Example:
  $ mkdir -p ./man && unifi docs man --dir ./man
  $ man ./man/unifi.1`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			dir, _ := cmd.Flags().GetString("dir")

			header := &doc.GenManHeader{
				Title:   "UNIFI",
				Section: "1",
			}

			if err := doc.GenManTree(cmd.Root(), header, dir); err != nil {
				return fmt.Errorf("generating man pages: %w", err)
			}

			fmt.Fprintf(cmd.ErrOrStderr(), "Man pages written to %s\n", dir)

			return nil
		},
	}

	cmd.Flags().String("dir", "./man", "Output directory for man pages")

	return cmd
}
