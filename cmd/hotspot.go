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

func newHotspotCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "hotspot",
		Short: "Hotspot voucher commands",
	}

	cmd.AddCommand(newHotspotVouchersCmd())

	return cmd
}

func newHotspotVouchersCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "vouchers",
		Short: "List hotspot vouchers",
		RunE: func(_ *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewHotspotService(client)

				vouchers, err := svc.ListVouchers(ctx)
				if err != nil {
					return err
				}

				return output.NewFormatter(cfg.Output).Format(os.Stdout, vouchers)
			})
		},
	}
}
