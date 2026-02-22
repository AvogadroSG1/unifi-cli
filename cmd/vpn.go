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

func newVPNCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "vpn",
		Short: "VPN configuration commands",
	}

	cmd.AddCommand(newVPNListCmd())
	cmd.AddCommand(newVPNToggleCmd())
	cmd.AddCommand(newVPNSetStateCmd())

	return cmd
}

func newVPNListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List VPN configurations",
		Example: `  # List VPN configurations
  unifi vpn list

  # Filter by name
  unifi vpn list --filter name=WireGuard

  # Output as JSON
  unifi vpn list --output json`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewVPNService(client)

				vpns, err := svc.List(ctx)
				if err != nil {
					return err
				}

				return formatOutput(cmd, cfg, vpns)
			})
		},
	}

	addFilterFlag(cmd)

	return cmd
}

func newVPNToggleCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "toggle",
		Short: "Toggle a VPN configuration on/off",
		Example: `  # Toggle a VPN on or off
  unifi vpn toggle --id abc123

  # Skip confirmation
  unifi vpn toggle --id abc123 --yes`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			id, _ := cmd.Flags().GetString("id")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.Required("id", id); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewVPNService(client)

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

				preview := confirm.FormatAction("Toggle", "VPN configuration", id, details)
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

				fmt.Fprintf(os.Stderr, "VPN configuration toggled (enabled=%v).\n", newState)

				return nil
			})
		},
	}

	cmd.Flags().String("id", "", "VPN configuration ID (required)")
	_ = cmd.MarkFlagRequired("id")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}

func newVPNSetStateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "set-state",
		Short: "Explicitly enable or disable a VPN configuration",
		Example: `  # Enable a VPN
  unifi vpn set-state --id abc123 --enabled

  # Disable a VPN
  unifi vpn set-state --id abc123 --enabled=false --yes`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			id, _ := cmd.Flags().GetString("id")
			enabled, _ := cmd.Flags().GetBool("enabled")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.Required("id", id); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewVPNService(client)

				existing, err := svc.GetRaw(ctx, id)
				if err != nil {
					return err
				}

				currentEnabled, _ := existing["enabled"].(bool)
				name, _ := existing["name"].(string)
				details := map[string]string{
					"Name":    name,
					"Current": strconv.FormatBool(currentEnabled),
					"New":     strconv.FormatBool(enabled),
				}

				preview := confirm.FormatAction("Set state", "VPN configuration", id, details)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				if err := svc.SetState(ctx, id, enabled); err != nil {
					return err
				}

				fmt.Fprintf(os.Stderr, "VPN configuration state set (enabled=%v).\n", enabled)

				return nil
			})
		},
	}

	cmd.Flags().String("id", "", "VPN configuration ID (required)")
	_ = cmd.MarkFlagRequired("id")
	cmd.Flags().Bool("enabled", false, "Desired state (true=enable, false=disable)")
	_ = cmd.MarkFlagRequired("enabled")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}
