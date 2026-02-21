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

func newTrafficRoutesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "traffic-routes",
		Short: "Traffic route commands",
	}

	cmd.AddCommand(newTrafficRoutesListCmd())

	return cmd
}

func newTrafficRoutesListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all traffic routes",
		RunE: func(_ *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewTrafficRouteService(client)

				routes, err := svc.List(ctx)
				if err != nil {
					return err
				}

				return output.NewFormatter(cfg.Output).Format(os.Stdout, routes)
			})
		},
	}
}
