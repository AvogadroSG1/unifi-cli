package cmd

import (
	"context"
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
	"github.com/AvogadroSG1/unifi-cli/internal/config"
	"github.com/AvogadroSG1/unifi-cli/internal/confirm"
	"github.com/AvogadroSG1/unifi-cli/internal/service"
	"github.com/AvogadroSG1/unifi-cli/internal/validate"
)

func newTrafficRoutesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "traffic-routes",
		Short: "Traffic route commands",
	}

	cmd.AddCommand(newTrafficRoutesListCmd())
	cmd.AddCommand(newTrafficRoutesToggleCmd())
	cmd.AddCommand(newTrafficRoutesDeleteCmd())

	return cmd
}

func newTrafficRoutesListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all traffic routes",
		Example: `  # List all traffic routes
  unifi traffic-routes list

  # Filter by name
  unifi traffic-routes list --filter name=VPN

  # Output as JSON
  unifi traffic-routes list --output json`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewTrafficRouteService(client)

				routes, err := svc.List(ctx)
				if err != nil {
					return err
				}

				return formatOutput(cmd, cfg, routes)
			})
		},
	}

	addFilterFlag(cmd)

	return cmd
}

func newTrafficRoutesToggleCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "toggle",
		Short: "Toggle a traffic route on/off",
		Example: `  # Toggle a traffic route
  unifi traffic-routes toggle --id abc123

  # Skip confirmation
  unifi traffic-routes toggle --id abc123 --yes`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			id, _ := cmd.Flags().GetString("id")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.Required("id", id); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewTrafficRouteService(client)

				existing, err := svc.GetRaw(ctx, id)
				if err != nil {
					return err
				}

				currentEnabled, _ := existing["enabled"].(bool)
				name, _ := existing["name"].(string)
				details := map[string]string{
					"Name":    name,
					"Current": strconv.FormatBool(currentEnabled),
					"New":     strconv.FormatBool(!currentEnabled),
				}

				preview := confirm.FormatAction("Toggle", "traffic route", id, details)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				newState, err := svc.Toggle(ctx, id)
				if err != nil {
					return err
				}

				fmt.Fprintf(os.Stderr, "Traffic route toggled (enabled=%v).\n", newState)

				return nil
			})
		},
	}

	cmd.Flags().String("id", "", "Traffic route ID (required)")
	_ = cmd.MarkFlagRequired("id")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}

func newTrafficRoutesDeleteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete a traffic route",
		Example: `  # Delete a traffic route
  unifi traffic-routes delete --id abc123

  # Skip confirmation
  unifi traffic-routes delete --id abc123 --yes`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			id, _ := cmd.Flags().GetString("id")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.Required("id", id); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewTrafficRouteService(client)

				existing, err := svc.GetRaw(ctx, id)
				if err != nil {
					return err
				}

				name, _ := existing["name"].(string)
				details := map[string]string{
					"Name": name,
				}

				preview := confirm.FormatAction("Delete", "traffic route", id, details)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				if err := svc.Delete(ctx, id); err != nil {
					return err
				}

				fmt.Fprintf(os.Stderr, "Traffic route deleted.\n")

				return nil
			})
		},
	}

	cmd.Flags().String("id", "", "Traffic route ID (required)")
	_ = cmd.MarkFlagRequired("id")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}
