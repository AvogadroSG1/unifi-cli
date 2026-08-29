package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
	"github.com/AvogadroSG1/unifi-cli/internal/config"
	"github.com/AvogadroSG1/unifi-cli/internal/confirm"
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
		Example: `  # List events from the last 24 hours
  unifi events list

  # List last 10 events from the past week
  unifi events list --limit 10 --within-hours 168

  # Filter to security events matching a search term (requires v2 system-log API)
  unifi events list --category SECURITY --severity HIGH --severity VERY_HIGH --search camera

  # Output as JSON
  unifi events list --output json`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			limit, _ := cmd.Flags().GetInt("limit")
			withinHours, _ := cmd.Flags().GetInt("within-hours")
			search, _ := cmd.Flags().GetString("search")
			severities, _ := cmd.Flags().GetStringSlice("severity")
			categories, _ := cmd.Flags().GetStringSlice("category")

			if err := validate.OneOfEach("severity", severities, service.AllowedSeverities); err != nil {
				return err
			}

			if err := validate.OneOfEach("category", categories, service.AllowedCategories); err != nil {
				return err
			}

			filter := service.EventFilter{
				Search:     search,
				Severities: severities,
				Categories: categories,
			}

			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewEventService(client)

				events, err := svc.ListEvents(ctx, limit, withinHours, filter)
				if err != nil {
					return err
				}

				return formatOutput(cmd, cfg, events)
			})
		},
	}

	cmd.Flags().Int("limit", 100, "Maximum number of events to return")
	cmd.Flags().Int("within-hours", 24, "Only show events within this many hours")
	cmd.Flags().String("search", "", "Filter events by search text (requires controller v2 system-log API)")
	cmd.Flags().StringSlice("severity", nil, "Filter by severity, may be repeated (requires controller v2 system-log API): "+
		strings.Join(service.AllowedSeverities, ", "))
	cmd.Flags().StringSlice("category", nil, "Filter by category, may be repeated (requires controller v2 system-log API): "+
		strings.Join(service.AllowedCategories, ", "))
	addFilterFlag(cmd)

	return cmd
}

func newEventsAlarmsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "alarms",
		Short: "List alarms",
		Example: `  # List active alarms
  unifi events alarms

  # Output as JSON
  unifi events alarms --output json`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewEventService(client)

				alarms, err := svc.ListAlarms(ctx)
				if err != nil {
					return err
				}

				return formatOutput(cmd, cfg, alarms)
			})
		},
	}

	addFilterFlag(cmd)

	return cmd
}

func newEventsArchiveAlarmCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "archive-alarm",
		Short: "Archive (dismiss) a specific alarm",
		Example: `  # Archive a specific alarm
  unifi events archive-alarm --id abc123

  # Skip confirmation
  unifi events archive-alarm --id abc123 --yes`,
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
		Example: `  # Archive all active alarms
  unifi events archive-all-alarms

  # Skip confirmation
  unifi events archive-all-alarms --yes`,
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
