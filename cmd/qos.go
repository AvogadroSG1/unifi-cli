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

func newQoSCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "qos",
		Short: "QoS rule commands",
	}

	cmd.AddCommand(newQoSListCmd())
	cmd.AddCommand(newQoSToggleCmd())
	cmd.AddCommand(newQoSCreateCmd())
	cmd.AddCommand(newQoSUpdateCmd())
	cmd.AddCommand(newQoSDeleteCmd())

	return cmd
}

func newQoSListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all QoS rules",
		Example: `  # List all QoS rules
  unifi qos list

  # Filter by name
  unifi qos list --filter name=Gaming

  # Output as JSON
  unifi qos list --output json`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewQoSService(client)

				rules, err := svc.List(ctx)
				if err != nil {
					return err
				}

				return formatOutput(cmd, cfg, rules)
			})
		},
	}

	addFilterFlag(cmd)

	return cmd
}

func newQoSToggleCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "toggle",
		Short: "Toggle a QoS rule on/off",
		Example: `  # Toggle a QoS rule
  unifi qos toggle --id abc123

  # Skip confirmation
  unifi qos toggle --id abc123 --yes`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			id, _ := cmd.Flags().GetString("id")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.Required("id", id); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewQoSService(client)

				existing, err := svc.GetRaw(ctx, id)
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

				preview := confirm.FormatAction("Toggle", "QoS rule", id, details)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				newState, err := svc.Toggle(ctx, id)
				if err != nil {
					return err
				}

				fmt.Fprintf(os.Stderr, "QoS rule toggled (enabled=%v).\n", newState)

				return nil
			})
		},
	}

	cmd.Flags().String("id", "", "QoS rule ID (required)")
	_ = cmd.MarkFlagRequired("id")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}

func newQoSCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new QoS rule",
		Example: `  # Create a QoS rule
  unifi qos create --name "Gaming Priority"

  # Create and skip confirmation
  unifi qos create --name "Video Streaming" --yes`,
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

				details := map[string]string{
					"Name": name,
				}

				preview := confirm.FormatAction("Create", "QoS rule", "", details)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				svc := service.NewQoSService(client)

				result, err := svc.Create(ctx, params)
				if err != nil {
					return err
				}

				id, _ := result["_id"].(string)
				fmt.Fprintf(os.Stderr, "QoS rule created (id=%s).\n", id)

				return nil
			})
		},
	}

	cmd.Flags().String("name", "", "Rule name (required)")
	_ = cmd.MarkFlagRequired("name")
	cmd.Flags().Bool("enabled", true, "Enable the rule")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}

func newQoSUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update a QoS rule",
		Example: `  # Rename a QoS rule
  unifi qos update --id abc123 --name "VoIP Priority"

  # Disable a rule
  unifi qos update --id abc123 --enabled=false --yes`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			id, _ := cmd.Flags().GetString("id")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.Required("id", id); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewQoSService(client)

				existing, err := svc.GetRaw(ctx, id)
				if err != nil {
					return err
				}

				updates := map[string]any{}
				if cmd.Flags().Changed("name") {
					v, _ := cmd.Flags().GetString("name")
					updates["name"] = v
				}
				if cmd.Flags().Changed("enabled") {
					v, _ := cmd.Flags().GetBool("enabled")
					updates["enabled"] = v
				}

				if len(updates) == 0 {
					return errors.New("no updates specified")
				}

				name, _ := existing["name"].(string)
				preview := confirm.FormatDiff("Update", "QoS rule", id, existing, updates)
				if name != "" {
					preview = confirm.FormatDiff("Update", fmt.Sprintf("QoS rule %q", name), id, existing, updates)
				}
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				if err := svc.Update(ctx, id, updates); err != nil {
					return err
				}

				fmt.Fprintf(os.Stderr, "QoS rule updated.\n")

				return nil
			})
		},
	}

	cmd.Flags().String("id", "", "QoS rule ID (required)")
	_ = cmd.MarkFlagRequired("id")
	cmd.Flags().String("name", "", "New rule name")
	cmd.Flags().Bool("enabled", true, "Enable/disable the rule")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}

func newQoSDeleteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete a QoS rule",
		Example: `  # Delete a QoS rule
  unifi qos delete --id abc123

  # Skip confirmation
  unifi qos delete --id abc123 --yes`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			id, _ := cmd.Flags().GetString("id")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.Required("id", id); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewQoSService(client)

				existing, err := svc.GetRaw(ctx, id)
				if err != nil {
					return err
				}

				name, _ := existing["name"].(string)
				details := map[string]string{
					"Name": name,
				}

				preview := confirm.FormatAction("Delete", "QoS rule", id, details)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				if err := svc.Delete(ctx, id); err != nil {
					return err
				}

				fmt.Fprintf(os.Stderr, "QoS rule deleted.\n")

				return nil
			})
		},
	}

	cmd.Flags().String("id", "", "QoS rule ID (required)")
	_ = cmd.MarkFlagRequired("id")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}
