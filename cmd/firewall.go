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

func newFirewallCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "firewall",
		Short: "Firewall policy, zone, and IP group commands",
	}

	cmd.AddCommand(newFirewallPoliciesCmd())
	cmd.AddCommand(newFirewallZonesCmd())
	cmd.AddCommand(newFirewallIPGroupsCmd())

	return cmd
}

func newFirewallPoliciesCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "policies",
		Short: "List firewall policies",
		RunE: func(_ *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewFirewallService(client)

				policies, err := svc.ListPolicies(ctx)
				if err != nil {
					return err
				}

				return output.NewFormatter(cfg.Output).Format(os.Stdout, policies)
			})
		},
	}
}

func newFirewallZonesCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "zones",
		Short: "List firewall zones",
		RunE: func(_ *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewFirewallService(client)

				zones, err := svc.ListZones(ctx)
				if err != nil {
					return err
				}

				return output.NewFormatter(cfg.Output).Format(os.Stdout, zones)
			})
		},
	}
}

func newFirewallIPGroupsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "ip-groups",
		Short: "List IP groups",
		RunE: func(_ *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewFirewallService(client)

				groups, err := svc.ListIPGroups(ctx)
				if err != nil {
					return err
				}

				return output.NewFormatter(cfg.Output).Format(os.Stdout, groups)
			})
		},
	}
}
