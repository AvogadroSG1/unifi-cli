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

func newRoutesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "routes",
		Short: "Static route commands",
	}

	cmd.AddCommand(newRoutesListCmd())
	cmd.AddCommand(newRoutesCreateCmd())
	cmd.AddCommand(newRoutesUpdateCmd())

	return cmd
}

func newRoutesListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all static routes",
		Example: `  # List all static routes
  unifi routes list

  # Filter by name
  unifi routes list --filter name=VPN

  # Output as JSON
  unifi routes list --output json`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewRouteService(client)

				routes, err := svc.List(ctx)
				if err != nil {
					return err
				}

				return formatOutput(cmd, cfg, routes)
			})
		},
	}

	addFilterFlag(cmd)

	return cmd
}

func newRoutesCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new static route",
		Example: `  # Create a static route
  unifi routes create --name "Office subnet" --network 10.0.0.0/24 --nexthop 192.168.1.1

  # Create with custom distance
  unifi routes create --name "Backup" --network 10.1.0.0/16 --nexthop 192.168.1.254 --distance 10`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			name, _ := cmd.Flags().GetString("name")
			network, _ := cmd.Flags().GetString("network")
			nexthop, _ := cmd.Flags().GetString("nexthop")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.Required("name", name); err != nil {
				return err
			}
			if err := validate.Required("network", network); err != nil {
				return err
			}
			if err := validate.CIDR(network); err != nil {
				return err
			}
			if err := validate.Required("nexthop", nexthop); err != nil {
				return err
			}
			if err := validate.IP(nexthop); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				params := map[string]any{
					"name":                 name,
					"static-route_network": network,
					"static-route_nexthop": nexthop,
					"type":                 "static-route",
				}

				if cmd.Flags().Changed("distance") {
					v, _ := cmd.Flags().GetInt("distance")
					params["static-route_distance"] = v
				}
				if cmd.Flags().Changed("enabled") {
					v, _ := cmd.Flags().GetBool("enabled")
					params["enabled"] = v
				}
				if cmd.Flags().Changed("type") {
					v, _ := cmd.Flags().GetString("type")
					params["type"] = v
				}

				details := map[string]string{
					"Name":    name,
					"Network": network,
					"Nexthop": nexthop,
				}

				preview := confirm.FormatAction("Create", "route", "", details)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				svc := service.NewRouteService(client)

				result, err := svc.Create(ctx, params)
				if err != nil {
					return err
				}

				id, _ := result["_id"].(string)
				fmt.Fprintf(os.Stderr, "Route created (id=%s).\n", id)

				return nil
			})
		},
	}

	cmd.Flags().String("name", "", "Route name (required)")
	_ = cmd.MarkFlagRequired("name")
	cmd.Flags().String("network", "", "Destination network CIDR (required, e.g. 10.0.0.0/24)")
	_ = cmd.MarkFlagRequired("network")
	cmd.Flags().String("nexthop", "", "Next hop IP address (required)")
	_ = cmd.MarkFlagRequired("nexthop")
	cmd.Flags().Int("distance", 1, "Route distance/metric")
	cmd.Flags().Bool("enabled", true, "Enable the route")
	cmd.Flags().String("type", "static-route", "Route type")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}

func newRoutesUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update a static route",
		Example: `  # Update next hop
  unifi routes update --id abc123 --nexthop 192.168.1.254

  # Rename a route
  unifi routes update --id abc123 --name "New Route Name" --yes`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			id, _ := cmd.Flags().GetString("id")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.Required("id", id); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewRouteService(client)

				existing, err := svc.GetRaw(ctx, id)
				if err != nil {
					return err
				}

				updates := map[string]any{}
				if cmd.Flags().Changed("name") {
					v, _ := cmd.Flags().GetString("name")
					updates["name"] = v
				}
				if cmd.Flags().Changed("network") {
					v, _ := cmd.Flags().GetString("network")
					if err := validate.CIDR(v); err != nil {
						return err
					}
					updates["static-route_network"] = v
				}
				if cmd.Flags().Changed("nexthop") {
					v, _ := cmd.Flags().GetString("nexthop")
					if err := validate.IP(v); err != nil {
						return err
					}
					updates["static-route_nexthop"] = v
				}
				if cmd.Flags().Changed("distance") {
					v, _ := cmd.Flags().GetInt("distance")
					updates["static-route_distance"] = v
				}
				if cmd.Flags().Changed("enabled") {
					v, _ := cmd.Flags().GetBool("enabled")
					updates["enabled"] = v
				}

				if len(updates) == 0 {
					return errors.New("no updates specified")
				}

				name, _ := existing["name"].(string)
				preview := confirm.FormatDiff("Update", "route", id, existing, updates)
				if name != "" {
					preview = confirm.FormatDiff("Update", fmt.Sprintf("route %q", name), id, existing, updates)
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

				fmt.Fprintf(os.Stderr, "Route updated.\n")

				return nil
			})
		},
	}

	cmd.Flags().String("id", "", "Route ID (required)")
	_ = cmd.MarkFlagRequired("id")
	cmd.Flags().String("name", "", "New route name")
	cmd.Flags().String("network", "", "New destination network CIDR")
	cmd.Flags().String("nexthop", "", "New next hop IP")
	cmd.Flags().Int("distance", 1, "New route distance")
	cmd.Flags().Bool("enabled", true, "Enable/disable the route")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}
