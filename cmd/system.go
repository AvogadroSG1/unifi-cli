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
	"github.com/AvogadroSG1/unifi-cli/internal/output"
	"github.com/AvogadroSG1/unifi-cli/internal/service"
)

func newSystemCmd() *cobra.Command {
	systemCmd := &cobra.Command{
		Use:   "system",
		Short: "System information and health commands",
	}

	systemCmd.AddCommand(newSystemInfoCmd())
	systemCmd.AddCommand(newSystemHealthCmd())
	systemCmd.AddCommand(newSystemSiteSettingsCmd())
	systemCmd.AddCommand(newSystemSNMPCmd())
	systemCmd.AddCommand(newSystemUpdateSNMPCmd())

	return systemCmd
}

func newSystemInfoCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "info",
		Short: "Display controller system information",
		Long:  "Retrieves and displays the UniFi controller's system information including version, uptime, and IP address.",
		Example: `  # Show controller system info
  unifi system info

  # Output as JSON
  unifi system info --output json`,
		RunE: func(_ *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewSystemService(client)

				info, err := svc.GetSystemInfo(ctx)
				if err != nil {
					return err
				}

				return output.NewFormatter(cfg.Output).Format(os.Stdout, info)
			})
		},
	}
}

func newSystemHealthCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "health",
		Short: "Display network health status",
		Long:  "Retrieves network health data for all subsystems (WAN, LAN, WLAN).",
		Example: `  # Show network health status
  unifi system health

  # Output as YAML
  unifi system health --output yaml`,
		RunE: func(_ *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewSystemService(client)

				health, err := svc.GetNetworkHealth(ctx)
				if err != nil {
					return err
				}

				return output.NewFormatter(cfg.Output).Format(os.Stdout, health)
			})
		},
	}
}

func newSystemSiteSettingsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "site-settings",
		Short: "Display site settings",
		Example: `  # Show site settings
  unifi system site-settings

  # Output as JSON
  unifi system site-settings --output json`,
		RunE: func(_ *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewSystemService(client)

				settings, err := svc.GetSiteSettings(ctx)
				if err != nil {
					return err
				}

				return output.NewFormatter(cfg.Output).Format(os.Stdout, settings)
			})
		},
	}
}

func newSystemSNMPCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "snmp",
		Short: "Display SNMP settings",
		Example: `  # Show current SNMP settings
  unifi system snmp

  # Output as JSON
  unifi system snmp --output json`,
		RunE: func(_ *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewSystemService(client)

				settings, err := svc.GetSNMPSettings(ctx)
				if err != nil {
					return err
				}

				return output.NewFormatter(cfg.Output).Format(os.Stdout, settings)
			})
		},
	}
}

func newSystemUpdateSNMPCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update-snmp",
		Short: "Update SNMP settings",
		Example: `  # Enable SNMP with a community string
  unifi system update-snmp --enabled --community public

  # Disable SNMP, skip confirmation
  unifi system update-snmp --enabled=false --yes

  # Preview changes without applying
  unifi system update-snmp --enabled --community private --dry-run`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			enabled, _ := cmd.Flags().GetBool("enabled")
			community, _ := cmd.Flags().GetString("community")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewSystemService(client)

				details := map[string]string{
					"Enabled": strconv.FormatBool(enabled),
				}

				if community != "" {
					details["Community"] = community
				}

				preview := confirm.FormatAction("Update", "SNMP settings", "", details)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				if err := svc.UpdateSNMPSettings(ctx, enabled, community); err != nil {
					return err
				}

				fmt.Fprintln(os.Stderr, "SNMP settings updated successfully.")

				return nil
			})
		},
	}

	cmd.Flags().Bool("enabled", false, "Enable or disable SNMP")
	cmd.Flags().String("community", "", "SNMP community string")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}
