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

func newQoSCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "qos",
		Short: "QoS rule commands",
	}

	cmd.AddCommand(newQoSListCmd())

	return cmd
}

func newQoSListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all QoS rules",
		RunE: func(_ *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewQoSService(client)

				rules, err := svc.List(ctx)
				if err != nil {
					return err
				}

				return output.NewFormatter(cfg.Output).Format(os.Stdout, rules)
			})
		},
	}
}
