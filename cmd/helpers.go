package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
	"github.com/AvogadroSG1/unifi-cli/internal/config"
	"github.com/AvogadroSG1/unifi-cli/internal/output"
)

// runWithClient is a helper that loads config, creates an API client,
// connects, and hands control to the given function.
func runWithClient(fn func(ctx context.Context, client *api.Client, cfg *config.Config) error) error {
	cfg, err := config.Load(cfgViper)
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return err
	}

	client, err := api.NewClient(cfg)
	if err != nil {
		return fmt.Errorf("creating API client: %w", err)
	}

	ctx := context.Background()
	defer client.Close(ctx)

	controllerType := api.ParseControllerType(cfg.ControllerType)
	if err := client.ConnectWithSite(ctx, controllerType, cfg.Site); err != nil {
		return fmt.Errorf("connecting to controller: %w", err)
	}

	return fn(ctx, client, cfg)
}

// addFilterFlag registers the --filter flag on a command.
func addFilterFlag(cmd *cobra.Command) {
	cmd.Flags().StringSlice("filter", nil, "Filter results by key=value (case-insensitive substring match, repeatable)")
}

// formatOutput applies filters from --filter flag, then formats data to stdout.
func formatOutput(cmd *cobra.Command, cfg *config.Config, data any) error {
	filters, _ := cmd.Flags().GetStringSlice("filter")

	filtered, err := output.ApplyFilters(data, filters)
	if err != nil {
		return err
	}

	return output.NewFormatter(cfg.Output).Format(os.Stdout, filtered)
}
