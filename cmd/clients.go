package cmd

import (
	"context"
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
	"github.com/AvogadroSG1/unifi-cli/internal/config"
	"github.com/AvogadroSG1/unifi-cli/internal/confirm"
	"github.com/AvogadroSG1/unifi-cli/internal/output"
	"github.com/AvogadroSG1/unifi-cli/internal/service"
	"github.com/AvogadroSG1/unifi-cli/internal/validate"
)

func newClientsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "clients",
		Short: "Network client commands",
	}

	cmd.AddCommand(newClientsListCmd())
	cmd.AddCommand(newClientsAllCmd())
	cmd.AddCommand(newClientsBlockedCmd())
	cmd.AddCommand(newClientsLookupCmd())
	cmd.AddCommand(newClientsBlockCmd())
	cmd.AddCommand(newClientsUnblockCmd())
	cmd.AddCommand(newClientsReconnectCmd())
	cmd.AddCommand(newClientsAuthorizeGuestCmd())
	cmd.AddCommand(newClientsUnauthorizeGuestCmd())
	cmd.AddCommand(newClientsRenameCmd())
	cmd.AddCommand(newClientsSetIPCmd())

	return cmd
}

func newClientsListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List currently connected clients with RF quality",
		Long: `List currently connected clients, worst TX retry rate first.

Retry% and SNR are derived: the controller reports retry counters and signal
and noise separately, but no percentage or SNR for clients. Columns show a dash
where a value does not apply, such as any RF figure on a wired client.

JSON and YAML output additionally carry the raw counters and the untruncated
numeric fields.`,
		Example: `  # Connected clients, worst retry rate first
  unifi clients list

  # Filter by name
  unifi clients list --filter name=Peters

  # Only 2.4 GHz clients
  unifi clients list --filter band=2.4g

  # Output as JSON
  unifi clients list --output json`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewClientService(client)

				clients, err := svc.ListOnline(ctx)
				if err != nil {
					return err
				}

				return formatOutput(cmd, cfg, service.ToClientListRows(clients))
			})
		},
	}

	addFilterFlag(cmd)

	return cmd
}

func newClientsAllCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "all",
		Short: "List all known clients (including offline)",
		Example: `  # List all known clients
  unifi clients all

  # Filter by IP address
  unifi clients all --filter ip=192.168.1`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewClientService(client)

				clients, err := svc.ListAll(ctx)
				if err != nil {
					return err
				}

				return formatOutput(cmd, cfg, clients)
			})
		},
	}

	addFilterFlag(cmd)

	return cmd
}

func newClientsBlockedCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "blocked",
		Short: "List blocked clients",
		Example: `  # List blocked clients
  unifi clients blocked

  # Filter by MAC address
  unifi clients blocked --filter mac=aa:bb`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewClientService(client)

				clients, err := svc.ListBlocked(ctx)
				if err != nil {
					return err
				}

				return formatOutput(cmd, cfg, clients)
			})
		},
	}

	addFilterFlag(cmd)

	return cmd
}

func newClientsLookupCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "lookup",
		Short: "Look up a client by IP address",
		Example: `  # Look up a client by IP
  unifi clients lookup --ip 192.168.1.42

  # Output as JSON
  unifi clients lookup --ip 192.168.1.42 --output json`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ip, _ := cmd.Flags().GetString("ip")

			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewClientService(client)

				found, err := svc.LookupByIP(ctx, ip)
				if err != nil {
					return err
				}

				return output.NewFormatter(cfg.Output).Format(os.Stdout, found)
			})
		},
	}

	cmd.Flags().String("ip", "", "IP address to look up (required)")
	_ = cmd.MarkFlagRequired("ip")

	return cmd
}

func newClientsBlockCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "block",
		Short: "Block a client by MAC address",
		Example: `  # Block a client by MAC address
  unifi clients block --mac aa:bb:cc:dd:ee:ff

  # Skip confirmation prompt
  unifi clients block --mac aa:bb:cc:dd:ee:ff --yes`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			mac, _ := cmd.Flags().GetString("mac")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.MAC(mac); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewClientService(client)

				found, _ := svc.LookupByMAC(ctx, mac)
				details := map[string]string{}
				if found != nil {
					details["Name"] = found.Name
					details["IP"] = found.IP
				}

				preview := confirm.FormatAction("Block", "client", mac, details)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				if err := svc.Block(ctx, mac); err != nil {
					return err
				}

				fmt.Fprintln(os.Stderr, "Client blocked successfully.")

				return nil
			})
		},
	}

	cmd.Flags().String("mac", "", "MAC address of client to block (required)")
	_ = cmd.MarkFlagRequired("mac")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}

func newClientsUnblockCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "unblock",
		Short: "Unblock a client by MAC address",
		Example: `  # Unblock a client
  unifi clients unblock --mac aa:bb:cc:dd:ee:ff

  # Preview without applying
  unifi clients unblock --mac aa:bb:cc:dd:ee:ff --dry-run`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			mac, _ := cmd.Flags().GetString("mac")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.MAC(mac); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewClientService(client)

				found, _ := svc.LookupByMAC(ctx, mac)
				details := map[string]string{}
				if found != nil {
					details["Name"] = found.Name
					details["IP"] = found.IP
				}

				preview := confirm.FormatAction("Unblock", "client", mac, details)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				if err := svc.Unblock(ctx, mac); err != nil {
					return err
				}

				fmt.Fprintln(os.Stderr, "Client unblocked successfully.")

				return nil
			})
		},
	}

	cmd.Flags().String("mac", "", "MAC address of client to unblock (required)")
	_ = cmd.MarkFlagRequired("mac")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}

func newClientsReconnectCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "reconnect",
		Short: "Force a client to disconnect and reconnect",
		Example: `  # Force a client to reconnect
  unifi clients reconnect --mac aa:bb:cc:dd:ee:ff

  # Skip confirmation
  unifi clients reconnect --mac aa:bb:cc:dd:ee:ff --yes`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			mac, _ := cmd.Flags().GetString("mac")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.MAC(mac); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewClientService(client)

				preview := confirm.FormatAction("Reconnect", "client", mac, nil)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				if err := svc.Reconnect(ctx, mac); err != nil {
					return err
				}

				fmt.Fprintln(os.Stderr, "Client reconnect initiated.")

				return nil
			})
		},
	}

	cmd.Flags().String("mac", "", "MAC address of client to reconnect (required)")
	_ = cmd.MarkFlagRequired("mac")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}

func newClientsAuthorizeGuestCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "authorize-guest",
		Short: "Authorize a guest client",
		Example: `  # Authorize a guest for 60 minutes
  unifi clients authorize-guest --mac aa:bb:cc:dd:ee:ff --minutes 60

  # Authorize with bandwidth limits
  unifi clients authorize-guest --mac aa:bb:cc:dd:ee:ff --minutes 120 --up 1024 --down 2048`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			mac, _ := cmd.Flags().GetString("mac")
			minutes, _ := cmd.Flags().GetInt("minutes")
			up, _ := cmd.Flags().GetInt("up")
			down, _ := cmd.Flags().GetInt("down")
			bytes, _ := cmd.Flags().GetInt("bytes")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.MAC(mac); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewClientService(client)

				details := map[string]string{
					"Minutes": strconv.Itoa(minutes),
				}

				if up > 0 {
					details["Up (Kbps)"] = strconv.Itoa(up)
				}

				if down > 0 {
					details["Down (Kbps)"] = strconv.Itoa(down)
				}

				if bytes > 0 {
					details["Bytes (MB)"] = strconv.Itoa(bytes)
				}

				preview := confirm.FormatAction("Authorize guest", "client", mac, details)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				if err := svc.AuthorizeGuest(ctx, service.AuthorizeGuestParams{
					MAC:     mac,
					Minutes: minutes,
					Up:      up,
					Down:    down,
					Bytes:   bytes,
				}); err != nil {
					return err
				}

				fmt.Fprintln(os.Stderr, "Guest authorized successfully.")

				return nil
			})
		},
	}

	cmd.Flags().String("mac", "", "MAC address of guest client (required)")
	_ = cmd.MarkFlagRequired("mac")
	cmd.Flags().Int("minutes", 0, "Authorization duration in minutes (required)")
	_ = cmd.MarkFlagRequired("minutes")
	cmd.Flags().Int("up", 0, "Upload bandwidth limit in Kbps")
	cmd.Flags().Int("down", 0, "Download bandwidth limit in Kbps")
	cmd.Flags().Int("bytes", 0, "Data transfer limit in MB")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}

func newClientsUnauthorizeGuestCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "unauthorize-guest",
		Short: "Remove authorization for a guest client",
		Example: `  # Remove guest authorization
  unifi clients unauthorize-guest --mac aa:bb:cc:dd:ee:ff

  # Skip confirmation
  unifi clients unauthorize-guest --mac aa:bb:cc:dd:ee:ff --yes`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			mac, _ := cmd.Flags().GetString("mac")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.MAC(mac); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewClientService(client)

				preview := confirm.FormatAction("Unauthorize guest", "client", mac, nil)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				if err := svc.UnauthorizeGuest(ctx, mac); err != nil {
					return err
				}

				fmt.Fprintln(os.Stderr, "Guest unauthorized successfully.")

				return nil
			})
		},
	}

	cmd.Flags().String("mac", "", "MAC address of guest client (required)")
	_ = cmd.MarkFlagRequired("mac")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}

func newClientsRenameCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rename",
		Short: "Rename a client",
		Example: `  # Rename a client
  unifi clients rename --mac aa:bb:cc:dd:ee:ff --name "Peters Laptop"

  # Skip confirmation
  unifi clients rename --mac aa:bb:cc:dd:ee:ff --name "Peters Laptop" --yes`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			mac, _ := cmd.Flags().GetString("mac")
			name, _ := cmd.Flags().GetString("name")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.MAC(mac); err != nil {
				return err
			}

			if err := validate.Required("name", name); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewClientService(client)

				found, _ := svc.LookupByMAC(ctx, mac)
				details := map[string]string{
					"New name": name,
				}

				if found != nil {
					details["Current name"] = found.Name
				}

				preview := confirm.FormatAction("Rename", "client", mac, details)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				if err := svc.Rename(ctx, mac, name); err != nil {
					return err
				}

				fmt.Fprintln(os.Stderr, "Client renamed successfully.")

				return nil
			})
		},
	}

	cmd.Flags().String("mac", "", "MAC address of client to rename (required)")
	_ = cmd.MarkFlagRequired("mac")
	cmd.Flags().String("name", "", "New name for the client (required)")
	_ = cmd.MarkFlagRequired("name")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}

func newClientsSetIPCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "set-ip",
		Short: "Set IP configuration for a client",
		Example: `  # Assign a fixed IP to a client
  unifi clients set-ip --mac aa:bb:cc:dd:ee:ff --fixed-ip 192.168.1.100 --use-fixedip

  # Set a local DNS record
  unifi clients set-ip --mac aa:bb:cc:dd:ee:ff --dns-record myhost --dns-enabled`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			mac, _ := cmd.Flags().GetString("mac")
			fixedIP, _ := cmd.Flags().GetString("fixed-ip")
			dnsRecord, _ := cmd.Flags().GetString("dns-record")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.MAC(mac); err != nil {
				return err
			}

			if fixedIP != "" {
				if err := validate.IP(fixedIP); err != nil {
					return err
				}
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewClientService(client)

				params := service.SetIPParams{MAC: mac}
				details := map[string]string{}

				if fixedIP != "" {
					params.FixedIP = fixedIP
					details["Fixed IP"] = fixedIP
				}

				if cmd.Flags().Changed("use-fixedip") {
					val, _ := cmd.Flags().GetBool("use-fixedip")
					params.UseFixedIP = &val
					details["Use fixed IP"] = strconv.FormatBool(val)
				}

				if dnsRecord != "" {
					params.DNSRecord = dnsRecord
					details["DNS record"] = dnsRecord
				}

				if cmd.Flags().Changed("dns-enabled") {
					val, _ := cmd.Flags().GetBool("dns-enabled")
					params.DNSEnabled = &val
					details["DNS enabled"] = strconv.FormatBool(val)
				}

				preview := confirm.FormatAction("Set IP", "client", mac, details)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				if err := svc.SetIP(ctx, params); err != nil {
					return err
				}

				fmt.Fprintln(os.Stderr, "Client IP configuration updated.")

				return nil
			})
		},
	}

	cmd.Flags().String("mac", "", "MAC address of client (required)")
	_ = cmd.MarkFlagRequired("mac")
	cmd.Flags().String("fixed-ip", "", "Fixed IP address")
	cmd.Flags().Bool("use-fixedip", false, "Enable/disable fixed IP")
	cmd.Flags().String("dns-record", "", "Local DNS record")
	cmd.Flags().Bool("dns-enabled", false, "Enable/disable local DNS")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}
