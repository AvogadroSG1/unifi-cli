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

func newWLANsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "wlans",
		Short: "Wireless network commands",
	}

	cmd.AddCommand(newWLANsListCmd())

	return cmd
}

func newWLANsListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all wireless networks",
		RunE: func(_ *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewNetworkService(client)

				wlans, err := svc.ListWLANs(ctx)
				if err != nil {
					return err
				}

				return output.NewFormatter(cfg.Output).Format(os.Stdout, wlans)
			})
		},
	}
}
