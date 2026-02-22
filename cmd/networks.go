package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
	"github.com/AvogadroSG1/unifi-cli/internal/config"
	"github.com/AvogadroSG1/unifi-cli/internal/confirm"
	"github.com/AvogadroSG1/unifi-cli/internal/service"
	"github.com/AvogadroSG1/unifi-cli/internal/validate"
)

func newNetworksCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "networks",
		Short: "Network configuration commands",
	}

	cmd.AddCommand(newNetworksListCmd())
	cmd.AddCommand(newNetworksCreateCmd())
	cmd.AddCommand(newNetworksUpdateCmd())
	cmd.AddCommand(newNetworksDeleteCmd())

	return cmd
}

func newNetworksListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all networks",
		Example: `  # List all networks
  unifi networks list

  # Filter by name
  unifi networks list --filter name=LAN

  # Output as JSON
  unifi networks list --output json`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewNetworkService(client)

				networks, err := svc.ListNetworks(ctx)
				if err != nil {
					return err
				}

				return formatOutput(cmd, cfg, networks)
			})
		},
	}

	addFilterFlag(cmd)

	return cmd
}

func newNetworksCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new network",
		Example: `  # Create a corporate network
  unifi networks create --name "Office LAN" --purpose corporate

  # Create a VLAN-tagged network
  unifi networks create --name "IoT" --purpose corporate --vlan-enabled --vlan 100`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			name, _ := cmd.Flags().GetString("name")
			purpose, _ := cmd.Flags().GetString("purpose")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.Required("name", name); err != nil {
				return err
			}
			if err := validate.Required("purpose", purpose); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				params := map[string]any{
					"name":    name,
					"purpose": purpose,
				}

				if cmd.Flags().Changed("vlan-enabled") {
					v, _ := cmd.Flags().GetBool("vlan-enabled")
					params["vlan_enabled"] = v
				}
				if cmd.Flags().Changed("vlan") {
					v, _ := cmd.Flags().GetInt("vlan")
					params["vlan"] = v
				}
				if cmd.Flags().Changed("enabled") {
					v, _ := cmd.Flags().GetBool("enabled")
					params["enabled"] = v
				}

				details := map[string]string{
					"Name":    name,
					"Purpose": purpose,
				}

				preview := confirm.FormatAction("Create", "network", "", details)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				svc := service.NewNetworkService(client)

				result, err := svc.CreateNetwork(ctx, params)
				if err != nil {
					return err
				}

				id, _ := result["_id"].(string)
				fmt.Fprintf(os.Stderr, "Network created (id=%s).\n", id)

				return nil
			})
		},
	}

	cmd.Flags().String("name", "", "Network name (required)")
	_ = cmd.MarkFlagRequired("name")
	cmd.Flags().String("purpose", "", "Network purpose (required, e.g. corporate)")
	_ = cmd.MarkFlagRequired("purpose")
	cmd.Flags().Bool("vlan-enabled", false, "Enable VLAN tagging")
	cmd.Flags().Int("vlan", 0, "VLAN ID")
	cmd.Flags().Bool("enabled", true, "Enable the network")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}

func newNetworksUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update a network configuration",
		Example: `  # Rename a network
  unifi networks update --id abc123 --name "Guest WiFi"

  # Change VLAN ID
  unifi networks update --id abc123 --vlan 200 --yes`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			id, _ := cmd.Flags().GetString("id")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.Required("id", id); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewNetworkService(client)

				existing, err := svc.GetRawNetwork(ctx, id)
				if err != nil {
					return err
				}

				updates := map[string]any{}
				if cmd.Flags().Changed("name") {
					v, _ := cmd.Flags().GetString("name")
					updates["name"] = v
				}
				if cmd.Flags().Changed("vlan") {
					v, _ := cmd.Flags().GetInt("vlan")
					updates["vlan"] = v
				}
				if cmd.Flags().Changed("vlan-enabled") {
					v, _ := cmd.Flags().GetBool("vlan-enabled")
					updates["vlan_enabled"] = v
				}
				if cmd.Flags().Changed("enabled") {
					v, _ := cmd.Flags().GetBool("enabled")
					updates["enabled"] = v
				}

				if len(updates) == 0 {
					return errors.New("no updates specified")
				}

				name, _ := existing["name"].(string)
				preview := confirm.FormatDiff("Update", "network", id, existing, updates)
				if name != "" {
					preview = confirm.FormatDiff("Update", fmt.Sprintf("network %q", name), id, existing, updates)
				}
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				if err := svc.UpdateNetwork(ctx, id, updates); err != nil {
					return err
				}

				fmt.Fprintf(os.Stderr, "Network updated.\n")

				return nil
			})
		},
	}

	cmd.Flags().String("id", "", "Network ID (required)")
	_ = cmd.MarkFlagRequired("id")
	cmd.Flags().String("name", "", "New network name")
	cmd.Flags().Int("vlan", 0, "New VLAN ID")
	cmd.Flags().Bool("vlan-enabled", false, "Enable/disable VLAN tagging")
	cmd.Flags().Bool("enabled", true, "Enable/disable the network")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}

func newNetworksDeleteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete a network",
		Example: `  # Delete a network
  unifi networks delete --id abc123

  # Skip confirmation
  unifi networks delete --id abc123 --yes`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			id, _ := cmd.Flags().GetString("id")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.Required("id", id); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewNetworkService(client)

				existing, err := svc.GetRawNetwork(ctx, id)
				if err != nil {
					return err
				}

				name, _ := existing["name"].(string)
				details := map[string]string{
					"Name": name,
				}

				preview := confirm.FormatAction("Delete", "network", id, details)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				if err := svc.DeleteNetwork(ctx, id); err != nil {
					return err
				}

				fmt.Fprintf(os.Stderr, "Network deleted.\n")

				return nil
			})
		},
	}

	cmd.Flags().String("id", "", "Network ID (required)")
	_ = cmd.MarkFlagRequired("id")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}
