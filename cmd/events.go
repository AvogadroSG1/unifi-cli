package cmd

import (
	"context"
	"os"

	"github.com/spf13/cobra"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
	"github.com/AvogadroSG1/unifi-cli/internal/config"
	"github.com/AvogadroSG1/unifi-cli/internal/output"
	"github.com/AvogadroSG1/unifi-cli/internal/service"
)

func newEventsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "events",
		Short: "Event and alarm commands",
	}

	cmd.AddCommand(newEventsListCmd())
	cmd.AddCommand(newEventsAlarmsCmd())

	return cmd
}

func newEventsListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List recent events",
		RunE: func(cmd *cobra.Command, _ []string) error {
			limit, _ := cmd.Flags().GetInt("limit")
			withinHours, _ := cmd.Flags().GetInt("within-hours")

			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewEventService(client)

				events, err := svc.ListEvents(ctx, limit, withinHours)
				if err != nil {
					return err
				}

				return output.NewFormatter(cfg.Output).Format(os.Stdout, events)
			})
		},
	}

	cmd.Flags().Int("limit", 100, "Maximum number of events to return")
	cmd.Flags().Int("within-hours", 24, "Only show events within this many hours")

	return cmd
}

func newEventsAlarmsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "alarms",
		Short: "List alarms",
		RunE: func(_ *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewEventService(client)

				alarms, err := svc.ListAlarms(ctx)
				if err != nil {
					return err
				}

				return output.NewFormatter(cfg.Output).Format(os.Stdout, alarms)
			})
		},
	}
}
