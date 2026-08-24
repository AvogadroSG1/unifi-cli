package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
	"github.com/AvogadroSG1/unifi-cli/internal/config"
	"github.com/AvogadroSG1/unifi-cli/internal/confirm"
	"github.com/AvogadroSG1/unifi-cli/internal/service"
	"github.com/AvogadroSG1/unifi-cli/internal/validate"
)

func newWLANsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "wlans",
		Short: "Wireless network commands",
	}

	cmd.AddCommand(newWLANsListCmd())
	cmd.AddCommand(newWLANsGetCmd())
	cmd.AddCommand(newWLANsSetCmd())
	cmd.AddCommand(newWLANsToggleCmd())
	cmd.AddCommand(newWLANsCreateCmd())
	cmd.AddCommand(newWLANsUpdateCmd())
	cmd.AddCommand(newWLANsDeleteCmd())

	return cmd
}

func newWLANsListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all wireless networks",
		Example: `  # List all WLANs
  unifi wlans list

  # Filter by name
  unifi wlans list --filter name=Guest

  # Output as JSON
  unifi wlans list --output json`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewNetworkService(client)

				wlans, err := svc.ListWLANs(ctx)
				if err != nil {
					return err
				}

				return formatOutput(cmd, cfg, wlans)
			})
		},
	}

	addFilterFlag(cmd)

	return cmd
}

func newWLANsToggleCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "toggle",
		Short: "Toggle a WLAN on/off",
		Example: `  # Toggle a WLAN on or off
  unifi wlans toggle --id abc123

  # Skip confirmation
  unifi wlans toggle --id abc123 --yes`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			id, _ := cmd.Flags().GetString("id")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.Required("id", id); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewNetworkService(client)

				existing, err := svc.GetRawWLAN(ctx, id)
				if err != nil {
					return err
				}

				currentEnabled, _ := existing["enabled"].(bool)
				name, _ := existing["name"].(string)
				details := map[string]string{
					"Name":    name,
					"Current": strconv.FormatBool(currentEnabled),
					"New":     strconv.FormatBool(!currentEnabled),
				}

				preview := confirm.FormatAction("Toggle", "WLAN", id, details)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				newState, err := svc.ToggleWLAN(ctx, id)
				if err != nil {
					return err
				}

				fmt.Fprintf(os.Stderr, "WLAN toggled (enabled=%v).\n", newState)

				return nil
			})
		},
	}

	cmd.Flags().String("id", "", "WLAN ID (required)")
	_ = cmd.MarkFlagRequired("id")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}

func newWLANsCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new wireless network",
		Example: `  # Create a WPA-secured WLAN
  unifi wlans create --name "Home WiFi" --security wpapsk --passphrase "s3cret!"

  # Create an open WLAN
  unifi wlans create --name "Guest" --security open --yes`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			name, _ := cmd.Flags().GetString("name")
			security, _ := cmd.Flags().GetString("security")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.Required("name", name); err != nil {
				return err
			}
			if err := validate.Required("security", security); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				params := map[string]any{
					"name":     name,
					"security": security,
				}

				if cmd.Flags().Changed("passphrase") {
					v, _ := cmd.Flags().GetString("passphrase")
					params["x_passphrase"] = v
				}
				if cmd.Flags().Changed("enabled") {
					v, _ := cmd.Flags().GetBool("enabled")
					params["enabled"] = v
				}

				details := map[string]string{
					"Name":     name,
					"Security": security,
				}

				preview := confirm.FormatAction("Create", "WLAN", "", details)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				svc := service.NewNetworkService(client)

				result, err := svc.CreateWLAN(ctx, params)
				if err != nil {
					return err
				}

				id, _ := result["_id"].(string)
				fmt.Fprintf(os.Stderr, "WLAN created (id=%s).\n", id)

				return nil
			})
		},
	}

	cmd.Flags().String("name", "", "WLAN name (required)")
	_ = cmd.MarkFlagRequired("name")
	cmd.Flags().String("security", "", "Security mode (required, e.g. wpapsk, open)")
	_ = cmd.MarkFlagRequired("security")
	cmd.Flags().String("passphrase", "", "WPA passphrase")
	cmd.Flags().Bool("enabled", true, "Enable the WLAN")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}

func newWLANsUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update a wireless network",
		Example: `  # Change WLAN name
  unifi wlans update --id abc123 --name "New SSID"

  # Update passphrase
  unifi wlans update --id abc123 --passphrase "newP@ss!" --yes`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			id, _ := cmd.Flags().GetString("id")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.Required("id", id); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewNetworkService(client)

				existing, err := svc.GetRawWLAN(ctx, id)
				if err != nil {
					return err
				}

				updates := map[string]any{}
				if cmd.Flags().Changed("name") {
					v, _ := cmd.Flags().GetString("name")
					updates["name"] = v
				}
				if cmd.Flags().Changed("security") {
					v, _ := cmd.Flags().GetString("security")
					updates["security"] = v
				}
				if cmd.Flags().Changed("passphrase") {
					v, _ := cmd.Flags().GetString("passphrase")
					updates["x_passphrase"] = v
				}
				if cmd.Flags().Changed("enabled") {
					v, _ := cmd.Flags().GetBool("enabled")
					updates["enabled"] = v
				}

				if len(updates) == 0 {
					return errors.New("no updates specified")
				}

				name, _ := existing["name"].(string)
				preview := confirm.FormatDiff("Update", "WLAN", id, existing, updates)
				if name != "" {
					preview = confirm.FormatDiff("Update", fmt.Sprintf("WLAN %q", name), id, existing, updates)
				}
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				if err := svc.UpdateWLAN(ctx, id, updates); err != nil {
					return err
				}

				fmt.Fprintf(os.Stderr, "WLAN updated.\n")

				return nil
			})
		},
	}

	cmd.Flags().String("id", "", "WLAN ID (required)")
	_ = cmd.MarkFlagRequired("id")
	cmd.Flags().String("name", "", "New WLAN name")
	cmd.Flags().String("security", "", "New security mode")
	cmd.Flags().String("passphrase", "", "New WPA passphrase")
	cmd.Flags().Bool("enabled", true, "Enable/disable the WLAN")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}

func newWLANsDeleteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete a wireless network",
		Example: `  # Delete a WLAN
  unifi wlans delete --id abc123

  # Skip confirmation
  unifi wlans delete --id abc123 --yes`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			id, _ := cmd.Flags().GetString("id")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.Required("id", id); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewNetworkService(client)

				existing, err := svc.GetRawWLAN(ctx, id)
				if err != nil {
					return err
				}

				name, _ := existing["name"].(string)
				details := map[string]string{
					"Name": name,
				}

				preview := confirm.FormatAction("Delete", "WLAN", id, details)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				if err := svc.DeleteWLAN(ctx, id); err != nil {
					return err
				}

				fmt.Fprintf(os.Stderr, "WLAN deleted.\n")

				return nil
			})
		},
	}

	cmd.Flags().String("id", "", "WLAN ID (required)")
	_ = cmd.MarkFlagRequired("id")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}
