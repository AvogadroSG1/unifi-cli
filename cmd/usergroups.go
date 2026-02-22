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

func newUserGroupsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "usergroups",
		Short: "User group commands",
	}

	cmd.AddCommand(newUserGroupsListCmd())
	cmd.AddCommand(newUserGroupsCreateCmd())
	cmd.AddCommand(newUserGroupsUpdateCmd())

	return cmd
}

func newUserGroupsListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all user groups",
		Example: `  # List all user groups
  unifi usergroups list

  # Filter by name
  unifi usergroups list --filter name=Default

  # Output as JSON
  unifi usergroups list --output json`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewUserGroupService(client)

				groups, err := svc.List(ctx)
				if err != nil {
					return err
				}

				return formatOutput(cmd, cfg, groups)
			})
		},
	}

	addFilterFlag(cmd)

	return cmd
}

func newUserGroupsCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new user group",
		Example: `  # Create a user group
  unifi usergroups create --name "IoT Devices"

  # Create with bandwidth limits
  unifi usergroups create --name "Guests" --max-down 5000 --max-up 1000 --yes`,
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

				if cmd.Flags().Changed("max-down") {
					v, _ := cmd.Flags().GetInt("max-down")
					params["qos_rate_max_down"] = v
				}
				if cmd.Flags().Changed("max-up") {
					v, _ := cmd.Flags().GetInt("max-up")
					params["qos_rate_max_up"] = v
				}

				details := map[string]string{
					"Name": name,
				}

				preview := confirm.FormatAction("Create", "user group", "", details)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				svc := service.NewUserGroupService(client)

				result, err := svc.Create(ctx, params)
				if err != nil {
					return err
				}

				id, _ := result["_id"].(string)
				fmt.Fprintf(os.Stderr, "User group created (id=%s).\n", id)

				return nil
			})
		},
	}

	cmd.Flags().String("name", "", "Group name (required)")
	_ = cmd.MarkFlagRequired("name")
	cmd.Flags().Int("max-down", -1, "Max download rate (kbps, -1 for unlimited)")
	cmd.Flags().Int("max-up", -1, "Max upload rate (kbps, -1 for unlimited)")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}

func newUserGroupsUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update a user group",
		Example: `  # Rename a user group
  unifi usergroups update --id abc123 --name "Power Users"

  # Update bandwidth limits
  unifi usergroups update --id abc123 --max-down 10000 --max-up 5000 --yes`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			id, _ := cmd.Flags().GetString("id")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.Required("id", id); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewUserGroupService(client)

				existing, err := svc.GetRaw(ctx, id)
				if err != nil {
					return err
				}

				updates := map[string]any{}
				if cmd.Flags().Changed("name") {
					v, _ := cmd.Flags().GetString("name")
					updates["name"] = v
				}
				if cmd.Flags().Changed("max-down") {
					v, _ := cmd.Flags().GetInt("max-down")
					updates["qos_rate_max_down"] = v
				}
				if cmd.Flags().Changed("max-up") {
					v, _ := cmd.Flags().GetInt("max-up")
					updates["qos_rate_max_up"] = v
				}

				if len(updates) == 0 {
					return errors.New("no updates specified")
				}

				name, _ := existing["name"].(string)
				preview := confirm.FormatDiff("Update", "user group", id, existing, updates)
				if name != "" {
					preview = confirm.FormatDiff("Update", fmt.Sprintf("user group %q", name), id, existing, updates)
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

				fmt.Fprintf(os.Stderr, "User group updated.\n")

				return nil
			})
		},
	}

	cmd.Flags().String("id", "", "User group ID (required)")
	_ = cmd.MarkFlagRequired("id")
	cmd.Flags().String("name", "", "New group name")
	cmd.Flags().Int("max-down", -1, "New max download rate (kbps)")
	cmd.Flags().Int("max-up", -1, "New max upload rate (kbps)")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}
