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

func newPortForwardsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "port-forwards",
		Short: "Port forwarding rule commands",
	}

	cmd.AddCommand(newPortForwardsListCmd())
	cmd.AddCommand(newPortForwardsToggleCmd())
	cmd.AddCommand(newPortForwardsCreateCmd())
	cmd.AddCommand(newPortForwardsUpdateCmd())
	cmd.AddCommand(newPortForwardsDeleteCmd())

	return cmd
}

func newPortForwardsListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all port forwarding rules",
		Example: `  # List all port forwarding rules
  unifi port-forwards list

  # Filter by name
  unifi port-forwards list --filter name=SSH

  # Output as JSON
  unifi port-forwards list --output json`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewPortForwardService(client)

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

func newPortForwardsToggleCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "toggle",
		Short: "Toggle a port forward rule on/off",
		Example: `  # Toggle a port forward rule
  unifi port-forwards toggle --id abc123

  # Skip confirmation
  unifi port-forwards toggle --id abc123 --yes`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			id, _ := cmd.Flags().GetString("id")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.Required("id", id); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewPortForwardService(client)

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

				preview := confirm.FormatAction("Toggle", "port forward", id, details)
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

				fmt.Fprintf(os.Stderr, "Port forward toggled (enabled=%v).\n", newState)

				return nil
			})
		},
	}

	cmd.Flags().String("id", "", "Port forward rule ID (required)")
	_ = cmd.MarkFlagRequired("id")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}

func newPortForwardsCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new port forwarding rule",
		Example: `  # Forward external port 8080 to internal host
  unifi port-forwards create --name "Web Server" --dst-port 8080 --fwd-port 80 --fwd-ip 192.168.1.50

  # Forward SSH with TCP-only protocol
  unifi port-forwards create --name "SSH" --dst-port 2222 --fwd-port 22 --fwd-ip 192.168.1.10 --proto tcp`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			name, _ := cmd.Flags().GetString("name")
			dstPort, _ := cmd.Flags().GetString("dst-port")
			fwdPort, _ := cmd.Flags().GetString("fwd-port")
			fwdIP, _ := cmd.Flags().GetString("fwd-ip")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.Required("name", name); err != nil {
				return err
			}
			if err := validate.Required("dst-port", dstPort); err != nil {
				return err
			}
			if err := validate.PortOrRange(dstPort); err != nil {
				return err
			}
			if err := validate.Required("fwd-port", fwdPort); err != nil {
				return err
			}
			if err := validate.PortOrRange(fwdPort); err != nil {
				return err
			}
			if err := validate.Required("fwd-ip", fwdIP); err != nil {
				return err
			}
			if err := validate.IP(fwdIP); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				params := map[string]any{
					"name":     name,
					"dst_port": dstPort,
					"fwd_port": fwdPort,
					"fwd":      fwdIP,
				}

				if cmd.Flags().Changed("proto") {
					v, _ := cmd.Flags().GetString("proto")
					params["proto"] = v
				}
				if cmd.Flags().Changed("enabled") {
					v, _ := cmd.Flags().GetBool("enabled")
					params["enabled"] = v
				}

				details := map[string]string{
					"Name":     name,
					"Dst Port": dstPort,
					"Fwd Port": fwdPort,
					"Fwd IP":   fwdIP,
				}

				preview := confirm.FormatAction("Create", "port forward", "", details)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				svc := service.NewPortForwardService(client)

				result, err := svc.Create(ctx, params)
				if err != nil {
					return err
				}

				id, _ := result["_id"].(string)
				fmt.Fprintf(os.Stderr, "Port forward created (id=%s).\n", id)

				return nil
			})
		},
	}

	cmd.Flags().String("name", "", "Rule name (required)")
	_ = cmd.MarkFlagRequired("name")
	cmd.Flags().String("dst-port", "", "Destination port or range (required)")
	_ = cmd.MarkFlagRequired("dst-port")
	cmd.Flags().String("fwd-port", "", "Forward port or range (required)")
	_ = cmd.MarkFlagRequired("fwd-port")
	cmd.Flags().String("fwd-ip", "", "Forward IP address (required)")
	_ = cmd.MarkFlagRequired("fwd-ip")
	cmd.Flags().String("proto", "tcp_udp", "Protocol (tcp, udp, tcp_udp)")
	cmd.Flags().Bool("enabled", true, "Enable the rule")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}

func newPortForwardsUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update a port forwarding rule",
		Example: `  # Change forward IP
  unifi port-forwards update --id abc123 --fwd-ip 192.168.1.60

  # Update destination port
  unifi port-forwards update --id abc123 --dst-port 9090 --yes`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			id, _ := cmd.Flags().GetString("id")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.Required("id", id); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewPortForwardService(client)

				existing, err := svc.GetRaw(ctx, id)
				if err != nil {
					return err
				}

				updates := map[string]any{}
				if cmd.Flags().Changed("name") {
					v, _ := cmd.Flags().GetString("name")
					updates["name"] = v
				}
				if cmd.Flags().Changed("dst-port") {
					v, _ := cmd.Flags().GetString("dst-port")
					if err := validate.PortOrRange(v); err != nil {
						return err
					}
					updates["dst_port"] = v
				}
				if cmd.Flags().Changed("fwd-port") {
					v, _ := cmd.Flags().GetString("fwd-port")
					if err := validate.PortOrRange(v); err != nil {
						return err
					}
					updates["fwd_port"] = v
				}
				if cmd.Flags().Changed("fwd-ip") {
					v, _ := cmd.Flags().GetString("fwd-ip")
					if err := validate.IP(v); err != nil {
						return err
					}
					updates["fwd"] = v
				}
				if cmd.Flags().Changed("proto") {
					v, _ := cmd.Flags().GetString("proto")
					updates["proto"] = v
				}
				if cmd.Flags().Changed("enabled") {
					v, _ := cmd.Flags().GetBool("enabled")
					updates["enabled"] = v
				}

				if len(updates) == 0 {
					return errors.New("no updates specified")
				}

				name, _ := existing["name"].(string)
				preview := confirm.FormatDiff("Update", "port forward", id, existing, updates)
				if name != "" {
					preview = confirm.FormatDiff("Update", fmt.Sprintf("port forward %q", name), id, existing, updates)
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

				fmt.Fprintf(os.Stderr, "Port forward updated.\n")

				return nil
			})
		},
	}

	cmd.Flags().String("id", "", "Port forward rule ID (required)")
	_ = cmd.MarkFlagRequired("id")
	cmd.Flags().String("name", "", "New rule name")
	cmd.Flags().String("dst-port", "", "New destination port or range")
	cmd.Flags().String("fwd-port", "", "New forward port or range")
	cmd.Flags().String("fwd-ip", "", "New forward IP address")
	cmd.Flags().String("proto", "", "New protocol")
	cmd.Flags().Bool("enabled", true, "Enable/disable the rule")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}

func newPortForwardsDeleteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete a port forwarding rule",
		Example: `  # Delete a port forward rule
  unifi port-forwards delete --id abc123

  # Skip confirmation
  unifi port-forwards delete --id abc123 --yes`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			id, _ := cmd.Flags().GetString("id")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.Required("id", id); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewPortForwardService(client)

				existing, err := svc.GetRaw(ctx, id)
				if err != nil {
					return err
				}

				name, _ := existing["name"].(string)
				details := map[string]string{
					"Name": name,
				}

				preview := confirm.FormatAction("Delete", "port forward", id, details)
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

				fmt.Fprintf(os.Stderr, "Port forward deleted.\n")

				return nil
			})
		},
	}

	cmd.Flags().String("id", "", "Port forward rule ID (required)")
	_ = cmd.MarkFlagRequired("id")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}
