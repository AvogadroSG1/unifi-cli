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

func newPortForwardsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "port-forwards",
		Short: "Port forwarding rule commands",
	}

	cmd.AddCommand(newPortForwardsListCmd())

	return cmd
}

func newPortForwardsListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all port forwarding rules",
		RunE: func(_ *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewPortForwardService(client)

				rules, err := svc.List(ctx)
				if err != nil {
					return err
				}

				return output.NewFormatter(cfg.Output).Format(os.Stdout, rules)
			})
		},
	}
}
