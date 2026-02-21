package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
	"github.com/AvogadroSG1/unifi-cli/internal/config"
	"github.com/AvogadroSG1/unifi-cli/internal/confirm"
	"github.com/AvogadroSG1/unifi-cli/internal/output"
	"github.com/AvogadroSG1/unifi-cli/internal/service"
	"github.com/AvogadroSG1/unifi-cli/internal/validate"
)

func newEventsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "events",
		Short: "Event and alarm commands",
	}

	cmd.AddCommand(newEventsListCmd())
	cmd.AddCommand(newEventsAlarmsCmd())
	cmd.AddCommand(newEventsArchiveAlarmCmd())
	cmd.AddCommand(newEventsArchiveAllAlarmsCmd())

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

func newEventsArchiveAlarmCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "archive-alarm",
		Short: "Archive (dismiss) a specific alarm",
		RunE: func(cmd *cobra.Command, _ []string) error {
			id, _ := cmd.Flags().GetString("id")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.Required("id", id); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewEventService(client)

				preview := confirm.FormatAction("Archive", "alarm", id, nil)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				if err := svc.ArchiveAlarm(ctx, id); err != nil {
					return err
				}

				fmt.Fprintln(os.Stderr, "Alarm archived successfully.")

				return nil
			})
		},
	}

	cmd.Flags().String("id", "", "Alarm ID to archive (required)")
	_ = cmd.MarkFlagRequired("id")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}

func newEventsArchiveAllAlarmsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "archive-all-alarms",
		Short: "Archive (dismiss) all active alarms",
		RunE: func(cmd *cobra.Command, _ []string) error {
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewEventService(client)

				preview := confirm.FormatAction("Archive all", "alarms", "", nil)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				if err := svc.ArchiveAllAlarms(ctx); err != nil {
					return err
				}

				fmt.Fprintln(os.Stderr, "All alarms archived successfully.")

				return nil
			})
		},
	}

	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}
