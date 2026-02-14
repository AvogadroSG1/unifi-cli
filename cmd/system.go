package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
	"github.com/AvogadroSG1/unifi-cli/internal/config"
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

	return systemCmd
}

func newSystemInfoCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "info",
		Short: "Display controller system information",
		Long:  "Retrieves and displays the UniFi controller's system information including version, uptime, and IP address.",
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
