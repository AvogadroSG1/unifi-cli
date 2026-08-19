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
	"github.com/AvogadroSG1/unifi-cli/internal/output"
	"github.com/AvogadroSG1/unifi-cli/internal/service"
)

// errNoWLANSelector is returned when neither --id nor --name identifies a WLAN.
var errNoWLANSelector = errors.New("specify the WLAN with --id or --name")

// errNoWLANUpdates is returned when `wlans set` is called with no setting flags.
var errNoWLANUpdates = errors.New("no settings specified")

func newWLANsGetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get",
		Short: "Show the full configuration of a wireless network",
		Long: `Show the full configuration of a wireless network.

The passphrase and IAPP key are masked in all output formats.`,
		Example: `  # By name
  unifi wlans get --name Torchwood

  # By ID, as JSON
  unifi wlans get --id 65b43d3277efa6152f1069e8 --output json`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			id, _ := cmd.Flags().GetString("id")
			name, _ := cmd.Flags().GetString("name")

			if id == "" && name == "" {
				return errNoWLANSelector
			}

			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewNetworkService(client)

				resolved, err := resolveWLANID(ctx, svc, id, name)
				if err != nil {
					return err
				}

				wlan, err := svc.GetRawWLAN(ctx, resolved)
				if err != nil {
					return err
				}

				return output.NewFormatter(cfg.Output).Format(os.Stdout, service.RedactWLAN(wlan))
			})
		},
	}

	cmd.Flags().String("id", "", "WLAN ID")
	cmd.Flags().String("name", "", "WLAN name (SSID)")

	return cmd
}

func newWLANsSetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "set",
		Short: "Change wireless network settings",
		Long: `Change wireless network settings.

Setting a minimum data rate also sets the rate mode to manual and enables the
band's rate flag. The controller silently recomputes a manual rate away unless
all three travel together, so a bare rate change would appear to succeed and do
nothing.

After the write the WLAN is re-read to confirm the change persisted -- some
controller versions accept a write and silently discard it.`,
		Example: `  # Raise the 2.4 GHz minimum data rate to 6 Mbps
  unifi wlans set --name Torchwood --min-rate-2g 6000

  # Enable multicast enhancement (mDNS / HomeKit discovery)
  unifi wlans set --name Torchwood --multicast-enhance=true

  # Preview without applying
  unifi wlans set --name Torchwood --pmf-mode optional --dry-run`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			id, _ := cmd.Flags().GetString("id")
			name, _ := cmd.Flags().GetString("name")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if id == "" && name == "" {
				return errNoWLANSelector
			}

			updates := wlanUpdatesFromFlags(cmd)
			if len(updates) == 0 {
				return errNoWLANUpdates
			}

			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewNetworkService(client)

				resolved, err := resolveWLANID(ctx, svc, id, name)
				if err != nil {
					return err
				}

				existing, err := svc.GetRawWLAN(ctx, resolved)
				if err != nil {
					return err
				}

				label, _ := existing["name"].(string)
				if label == "" {
					label = resolved
				}

				// Preview the expanded set, so the implied min-rate dependencies
				// are visible before they are applied rather than after.
				expanded := service.ApplyMinRateDependencies(updates)

				preview := confirm.FormatDiff(
					"Update",
					fmt.Sprintf("WLAN %q", label),
					resolved,
					service.RedactWLAN(existing),
					expanded,
				)

				proceed, err := confirm.New(yes, dryRun).Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				if _, err := svc.SetWLANConfig(ctx, resolved, updates); err != nil {
					return err
				}

				fmt.Fprintf(os.Stderr, "WLAN %q updated and verified.\n", label)

				return nil
			})
		},
	}

	cmd.Flags().String("id", "", "WLAN ID")
	cmd.Flags().String("name", "", "WLAN name (SSID)")
	cmd.Flags().Int("min-rate-2g", 0, "2.4 GHz minimum data rate in kbps (e.g. 6000 for 6 Mbps)")
	cmd.Flags().Int("min-rate-5g", 0, "5 GHz minimum data rate in kbps")
	cmd.Flags().Bool("multicast-enhance", false, "Convert multicast to unicast per client (helps mDNS/HomeKit)")
	cmd.Flags().String("pmf-mode", "", "Protected Management Frames: disabled, optional or required")
	cmd.Flags().String("wlan-band", "", "Restrict the SSID to a band: both, 2g or 5g")
	cmd.Flags().Bool("enabled", true, "Whether the SSID is broadcast")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}

// wlanUpdatesFromFlags builds the update map from only those flags the user
// actually set. Without the Changed() gate, defaults such as --enabled=true
// would be written on every invocation.
func wlanUpdatesFromFlags(cmd *cobra.Command) map[string]any {
	updates := map[string]any{}

	if cmd.Flags().Changed("min-rate-2g") {
		v, _ := cmd.Flags().GetInt("min-rate-2g")
		updates["minrate_ng_data_rate_kbps"] = v
	}

	if cmd.Flags().Changed("min-rate-5g") {
		v, _ := cmd.Flags().GetInt("min-rate-5g")
		updates["minrate_na_data_rate_kbps"] = v
	}

	if cmd.Flags().Changed("multicast-enhance") {
		v, _ := cmd.Flags().GetBool("multicast-enhance")
		updates["mcastenhance_enabled"] = v
	}

	if cmd.Flags().Changed("pmf-mode") {
		v, _ := cmd.Flags().GetString("pmf-mode")
		updates["pmf_mode"] = v
	}

	if cmd.Flags().Changed("wlan-band") {
		v, _ := cmd.Flags().GetString("wlan-band")
		updates["wlan_band"] = v
	}

	if cmd.Flags().Changed("enabled") {
		v, _ := cmd.Flags().GetBool("enabled")
		updates["enabled"] = v
	}

	return updates
}

// resolveWLANID turns an --id or --name selector into a WLAN ID. An explicit
// --id wins, so a name lookup is only made when needed.
func resolveWLANID(ctx context.Context, svc *service.NetworkService, id, name string) (string, error) {
	if id != "" {
		return id, nil
	}

	wlan, err := svc.LookupWLANByName(ctx, name)
	if err != nil {
		return "", err
	}

	return wlan.ID, nil
}
