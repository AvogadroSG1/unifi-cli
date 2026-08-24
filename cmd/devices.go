package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
	"github.com/AvogadroSG1/unifi-cli/internal/config"
	"github.com/AvogadroSG1/unifi-cli/internal/confirm"
	"github.com/AvogadroSG1/unifi-cli/internal/service"
	"github.com/AvogadroSG1/unifi-cli/internal/validate"
)

func newDevicesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "devices",
		Short: "Network device commands",
	}

	cmd.AddCommand(newDevicesListCmd())
	cmd.AddCommand(newDevicesRadiosCmd())
	cmd.AddCommand(newDevicesNeighborsCmd())
	cmd.AddCommand(newDevicesSetChannelCmd())
	cmd.AddCommand(newDevicesSetTxPowerCmd())
	cmd.AddCommand(newDevicesRebootCmd())
	cmd.AddCommand(newDevicesRenameCmd())
	cmd.AddCommand(newDevicesAdoptCmd())
	cmd.AddCommand(newDevicesUpgradeCmd())

	return cmd
}

func newDevicesListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all adopted devices",
		Example: `  # List all adopted devices
  unifi devices list

  # Filter by model
  unifi devices list --filter model=U7

  # Output as JSON
  unifi devices list --output json`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewDeviceService(client)

				devices, err := svc.List(ctx)
				if err != nil {
					return err
				}

				return formatOutput(cmd, cfg, devices)
			})
		},
	}

	addFilterFlag(cmd)

	return cmd
}

func newDevicesRebootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "reboot",
		Short: "Reboot a device by MAC address",
		Example: `  # Reboot a device
  unifi devices reboot --mac aa:bb:cc:dd:ee:ff

  # Skip confirmation
  unifi devices reboot --mac aa:bb:cc:dd:ee:ff --yes`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			mac, _ := cmd.Flags().GetString("mac")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.MAC(mac); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewDeviceService(client)

				found, _ := svc.LookupByMAC(ctx, mac)
				details := map[string]string{}
				if found != nil {
					details["Name"] = found.Name
					details["Model"] = found.Model
					details["IP"] = found.IP
				}

				preview := confirm.FormatAction("Reboot", "device", mac, details)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				if err := svc.Reboot(ctx, mac); err != nil {
					return err
				}

				fmt.Fprintln(os.Stderr, "Device reboot initiated.")

				return nil
			})
		},
	}

	cmd.Flags().String("mac", "", "MAC address of device to reboot (required)")
	_ = cmd.MarkFlagRequired("mac")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}

func newDevicesRenameCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rename",
		Short: "Rename a device",
		Example: `  # Rename a device
  unifi devices rename --mac aa:bb:cc:dd:ee:ff --name "Living Room AP"

  # Preview without applying
  unifi devices rename --mac aa:bb:cc:dd:ee:ff --name "Office AP" --dry-run`,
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
				svc := service.NewDeviceService(client)

				found, _ := svc.LookupByMAC(ctx, mac)
				details := map[string]string{
					"New name": name,
				}

				if found != nil {
					details["Current name"] = found.Name
				}

				preview := confirm.FormatAction("Rename", "device", mac, details)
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

				fmt.Fprintln(os.Stderr, "Device renamed successfully.")

				return nil
			})
		},
	}

	cmd.Flags().String("mac", "", "MAC address of device to rename (required)")
	_ = cmd.MarkFlagRequired("mac")
	cmd.Flags().String("name", "", "New name for the device (required)")
	_ = cmd.MarkFlagRequired("name")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}

func newDevicesAdoptCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "adopt",
		Short: "Adopt a device by MAC address",
		Example: `  # Adopt a new device
  unifi devices adopt --mac aa:bb:cc:dd:ee:ff

  # Skip confirmation
  unifi devices adopt --mac aa:bb:cc:dd:ee:ff --yes`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			mac, _ := cmd.Flags().GetString("mac")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.MAC(mac); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewDeviceService(client)

				preview := confirm.FormatAction("Adopt", "device", mac, nil)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				if err := svc.Adopt(ctx, mac); err != nil {
					return err
				}

				fmt.Fprintln(os.Stderr, "Device adoption initiated.")

				return nil
			})
		},
	}

	cmd.Flags().String("mac", "", "MAC address of device to adopt (required)")
	_ = cmd.MarkFlagRequired("mac")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}

func newDevicesUpgradeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "upgrade",
		Short: "Trigger firmware upgrade for a device",
		Example: `  # Upgrade device firmware
  unifi devices upgrade --mac aa:bb:cc:dd:ee:ff

  # Skip confirmation
  unifi devices upgrade --mac aa:bb:cc:dd:ee:ff --yes`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			mac, _ := cmd.Flags().GetString("mac")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.MAC(mac); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewDeviceService(client)

				found, _ := svc.LookupByMAC(ctx, mac)
				details := map[string]string{}
				if found != nil {
					details["Name"] = found.Name
					details["Current version"] = found.Version
				}

				preview := confirm.FormatAction("Upgrade", "device", mac, details)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				if err := svc.Upgrade(ctx, mac); err != nil {
					return err
				}

				fmt.Fprintln(os.Stderr, "Device upgrade initiated.")

				return nil
			})
		},
	}

	cmd.Flags().String("mac", "", "MAC address of device to upgrade (required)")
	_ = cmd.MarkFlagRequired("mac")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}
