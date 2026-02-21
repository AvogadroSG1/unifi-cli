package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
	"github.com/AvogadroSG1/unifi-cli/internal/config"
	"github.com/AvogadroSG1/unifi-cli/internal/confirm"
	"github.com/AvogadroSG1/unifi-cli/internal/output"
	"github.com/AvogadroSG1/unifi-cli/internal/service"
	"github.com/AvogadroSG1/unifi-cli/internal/validate"
)

func newFirewallCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "firewall",
		Short: "Firewall policy, zone, and IP group commands",
	}

	cmd.AddCommand(newFirewallPoliciesCmd())
	cmd.AddCommand(newFirewallZonesCmd())
	cmd.AddCommand(newFirewallIPGroupsCmd())
	cmd.AddCommand(newFirewallToggleCmd())
	cmd.AddCommand(newFirewallCreatePolicyCmd())
	cmd.AddCommand(newFirewallDeletePolicyCmd())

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

func newFirewallToggleCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "toggle",
		Short: "Toggle a firewall policy on/off",
		RunE: func(cmd *cobra.Command, _ []string) error {
			id, _ := cmd.Flags().GetString("id")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.Required("id", id); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewFirewallService(client)

				existing, err := svc.GetRawPolicy(ctx, id)
				if err != nil {
					return err
				}

				currentEnabled, _ := existing["enabled"].(bool)
				name, _ := existing["name"].(string)
				details := map[string]string{
					"Name":    name,
					"Current": fmt.Sprintf("%v", currentEnabled),
					"New":     fmt.Sprintf("%v", !currentEnabled),
				}

				preview := confirm.FormatAction("Toggle", "firewall policy", id, details)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				newState, err := svc.TogglePolicy(ctx, id)
				if err != nil {
					return err
				}

				fmt.Fprintf(os.Stderr, "Firewall policy toggled (enabled=%v).\n", newState)

				return nil
			})
		},
	}

	cmd.Flags().String("id", "", "Firewall policy ID (required)")
	_ = cmd.MarkFlagRequired("id")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}

func newFirewallCreatePolicyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create-policy",
		Short: "Create a new firewall policy",
		RunE: func(cmd *cobra.Command, _ []string) error {
			name, _ := cmd.Flags().GetString("name")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.Required("name", name); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				params := map[string]any{
					"name": name,
				}

				if cmd.Flags().Changed("enabled") {
					v, _ := cmd.Flags().GetBool("enabled")
					params["enabled"] = v
				}
				if cmd.Flags().Changed("action") {
					v, _ := cmd.Flags().GetString("action")
					params["action"] = v
				}
				if cmd.Flags().Changed("ruleset") {
					v, _ := cmd.Flags().GetString("ruleset")
					params["ruleset"] = v
				}

				details := map[string]string{
					"Name": name,
				}

				preview := confirm.FormatAction("Create", "firewall policy", "", details)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				svc := service.NewFirewallService(client)

				result, err := svc.CreatePolicy(ctx, params)
				if err != nil {
					return err
				}

				id, _ := result["_id"].(string)
				fmt.Fprintf(os.Stderr, "Firewall policy created (id=%s).\n", id)

				return nil
			})
		},
	}

	cmd.Flags().String("name", "", "Policy name (required)")
	_ = cmd.MarkFlagRequired("name")
	cmd.Flags().Bool("enabled", true, "Enable the policy")
	cmd.Flags().String("action", "", "Policy action (e.g. ALLOW, DROP)")
	cmd.Flags().String("ruleset", "", "Ruleset name")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}

func newFirewallDeletePolicyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete-policy",
		Short: "Delete a firewall policy",
		RunE: func(cmd *cobra.Command, _ []string) error {
			id, _ := cmd.Flags().GetString("id")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.Required("id", id); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewFirewallService(client)

				existing, err := svc.GetRawPolicy(ctx, id)
				if err != nil {
					return err
				}

				name, _ := existing["name"].(string)
				details := map[string]string{
					"Name": name,
				}

				preview := confirm.FormatAction("Delete", "firewall policy", id, details)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				if err := svc.DeletePolicy(ctx, id); err != nil {
					return err
				}

				fmt.Fprintf(os.Stderr, "Firewall policy deleted.\n")

				return nil
			})
		},
	}

	cmd.Flags().String("id", "", "Firewall policy ID (required)")
	_ = cmd.MarkFlagRequired("id")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}
