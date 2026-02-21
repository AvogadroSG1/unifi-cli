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

func newClientsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "clients",
		Short: "Network client commands",
	}

	cmd.AddCommand(newClientsListCmd())
	cmd.AddCommand(newClientsAllCmd())
	cmd.AddCommand(newClientsBlockedCmd())
	cmd.AddCommand(newClientsLookupCmd())

	return cmd
}

func newClientsListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List currently connected clients",
		RunE: func(_ *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewClientService(client)

				clients, err := svc.ListOnline(ctx)
				if err != nil {
					return err
				}

				return output.NewFormatter(cfg.Output).Format(os.Stdout, clients)
			})
		},
	}
}

func newClientsAllCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "all",
		Short: "List all known clients (including offline)",
		RunE: func(_ *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewClientService(client)

				clients, err := svc.ListAll(ctx)
				if err != nil {
					return err
				}

				return output.NewFormatter(cfg.Output).Format(os.Stdout, clients)
			})
		},
	}
}

func newClientsBlockedCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "blocked",
		Short: "List blocked clients",
		RunE: func(_ *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewClientService(client)

				clients, err := svc.ListBlocked(ctx)
				if err != nil {
					return err
				}

				return output.NewFormatter(cfg.Output).Format(os.Stdout, clients)
			})
		},
	}
}

func newClientsLookupCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "lookup",
		Short: "Look up a client by IP address",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ip, _ := cmd.Flags().GetString("ip")

			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewClientService(client)

				found, err := svc.LookupByIP(ctx, ip)
				if err != nil {
					return err
				}

				return output.NewFormatter(cfg.Output).Format(os.Stdout, found)
			})
		},
	}

	cmd.Flags().String("ip", "", "IP address to look up (required)")
	_ = cmd.MarkFlagRequired("ip")

	return cmd
}
