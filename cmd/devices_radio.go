package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
	"github.com/AvogadroSG1/unifi-cli/internal/config"
	"github.com/AvogadroSG1/unifi-cli/internal/confirm"
	"github.com/AvogadroSG1/unifi-cli/internal/service"
	"github.com/AvogadroSG1/unifi-cli/internal/validate"
)

func newDevicesRadiosCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "radios",
		Short: "List per-radio configuration and utilisation for all access points",
		Long: `List per-radio configuration and runtime telemetry for every access point.

Channel utilisation is split into the total and the share coming from other
transmitters (other%). A high other% means a congested channel rather than a
busy access point.`,
		Example: `  # Show every radio
  unifi devices radios

  # Only 2.4 GHz radios
  unifi devices radios --filter band=2.4g

  # Output as JSON
  unifi devices radios --output json`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewDeviceService(client)

				radios, err := svc.ListRadios(ctx)
				if err != nil {
					return err
				}

				return formatOutput(cmd, cfg, radios)
			})
		},
	}

	addFilterFlag(cmd)

	return cmd
}

func newDevicesNeighborsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "neighbors",
		Short: "List neighbouring access points seen by this site",
		Long: `List neighbouring access points, deduplicated by BSSID.

Every access point reports the same neighbours independently, so the raw scan
contains one record per observing AP. Records are deduplicated to the strongest
observation of each BSSID.

Signal is dBm. The controller also returns an "rssi" field on this endpoint,
but it is a 0-100 quality score rather than dBm, so it is not surfaced.

IMPORTANT: an access point only reports neighbours on the channel it is
currently tuned to. Channels no radio on this site occupies are therefore
unmeasured, not empty. In --summary the "scanned" column says which is which --
a channel showing zero neighbours and scanned=false has not been looked at, and
must not be read as clear. To measure a candidate channel, move a radio onto it
and re-scan.`,
		Example: `  # All neighbouring APs, strongest first
  unifi devices neighbors

  # Only 2.4 GHz, with a per-channel summary and scan coverage
  unifi devices neighbors --band 2g --summary`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			band, _ := cmd.Flags().GetString("band")
			summary, _ := cmd.Flags().GetBool("summary")

			radio := ""

			if band != "" {
				var err error
				if radio, err = validate.Band(band); err != nil {
					return err
				}
			}

			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewDeviceService(client)

				neighbors, err := svc.ListNeighbors(ctx, radio)
				if err != nil {
					return err
				}

				if summary {
					// A clean 2.4 GHz channel is the point of this view, so
					// list 1/6/11 even when they have no neighbours at all.
					var always []int
					if radio == validate.RadioNG {
						always = service.NonOverlapping24GHzChannels
					}

					// Access points only report neighbours on the channel they
					// currently occupy, so the radio table is what says which
					// rows were actually measured.
					radios, err := svc.ListRadios(ctx)
					if err != nil {
						return err
					}

					scanned := service.OccupiedChannels(radios, radio)
					usage := service.SummariseChannels(neighbors, always, scanned)

					warnUnscannedChannels(usage, scanned)

					return formatOutput(cmd, cfg, usage)
				}

				return formatOutput(cmd, cfg, neighbors)
			})
		},
	}

	cmd.Flags().String("band", "", "Restrict to a band (2g or 5g)")
	cmd.Flags().Bool("summary", false, "Show neighbour counts per channel instead of individual APs")
	addFilterFlag(cmd)

	return cmd
}

func newDevicesSetChannelCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "set-channel",
		Short: "Set the channel of one radio on an access point",
		Long: `Set the channel of one radio on an access point.

The radio restarts briefly when the channel changes, so connected clients will
be disconnected for a few seconds.

The controller requires the complete radio table on write, so the other radios
on the device are read and sent back unchanged. After the write the device is
re-read to confirm the change persisted -- some controller versions accept a
write and silently discard it.`,
		Example: `  # Move an AP's 2.4 GHz radio to channel 1
  unifi devices set-channel --mac e4:38:83:45:8e:1d --band 2g --channel 1

  # Preview without applying
  unifi devices set-channel --mac e4:38:83:45:8e:1d --band 2g --channel 1 --dry-run`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			mac, _ := cmd.Flags().GetString("mac")
			band, _ := cmd.Flags().GetString("band")
			channel, _ := cmd.Flags().GetInt("channel")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.MAC(mac); err != nil {
				return err
			}

			radio, err := validate.Band(band)
			if err != nil {
				return err
			}

			if err := validate.Channel(radio, channel); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewDeviceService(client)

				current, err := svc.GetRaw(ctx, mac)
				if err != nil {
					return err
				}

				existing, err := radioPreviewFields(current, radio)
				if err != nil {
					return err
				}

				name, _ := current["name"].(string)
				if name == "" {
					name = mac
				}

				preview := confirm.FormatDiff(
					"Set channel",
					fmt.Sprintf("%s radio on device %q", service.BandLabel(radio), name),
					mac,
					existing,
					map[string]any{"channel": channel},
				)

				proceed, err := confirm.New(yes, dryRun).Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				if err := svc.SetChannel(ctx, mac, radio, channel); err != nil {
					return err
				}

				fmt.Fprintf(os.Stderr, "Channel set to %d on the %s radio of %s.\n",
					channel, service.BandLabel(radio), name)

				return nil
			})
		},
	}

	cmd.Flags().String("mac", "", "MAC address of the access point (required)")
	cmd.Flags().String("band", "", "Band to change: 2g or 5g (required)")
	cmd.Flags().Int("channel", 0, "Channel number, or 0 for automatic (required)")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")
	_ = cmd.MarkFlagRequired("mac")
	_ = cmd.MarkFlagRequired("band")
	_ = cmd.MarkFlagRequired("channel")

	return cmd
}

func newDevicesSetTxPowerCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "set-tx-power",
		Short: "Set the transmit power of one radio on an access point",
		Long: `Set the transmit power of one radio on an access point.

The radio restarts briefly when the power changes, so connected clients will be
disconnected for a few seconds.

Lowering transmit power is the first step of RF tuning, ahead of channel
planning. An access point that transmits far louder than its clients can answer
creates an oversized cell: distant clients see a strong beacon and associate,
but their own transmissions cannot reliably get back, so the access point
retransmits. That shows up as a high TX retry rate rather than as weak signal,
and it is why a client can look well-connected while performing badly.

low, medium and high are firmware-defined steps within the radio's regulatory
range, so their dBm meaning depends on the model. Use custom with --dbm to set
an exact value.

The controller requires the complete radio table on write, so the other radios
on the device are read and sent back unchanged. After the write the device is
re-read to confirm the change persisted -- some controller versions accept a
write and silently discard it.`,
		Example: `  # Shrink a basement AP's 2.4 GHz cell so it stops holding upstairs clients
  unifi devices set-tx-power --mac f4:e2:c6:64:f2:58 --band 2g --mode medium

  # Set an exact value
  unifi devices set-tx-power --mac f4:e2:c6:64:f2:58 --band 2g --mode custom --dbm 17

  # Preview without applying
  unifi devices set-tx-power --mac f4:e2:c6:64:f2:58 --band 2g --mode medium --dry-run`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			mac, _ := cmd.Flags().GetString("mac")
			band, _ := cmd.Flags().GetString("band")
			modeFlag, _ := cmd.Flags().GetString("mode")
			dbm, _ := cmd.Flags().GetInt("dbm")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.MAC(mac); err != nil {
				return err
			}

			radio, err := validate.Band(band)
			if err != nil {
				return err
			}

			mode, err := validate.TxPowerMode(modeFlag)
			if err != nil {
				return err
			}

			if mode == validate.TxPowerCustom && !cmd.Flags().Changed("dbm") {
				return errCustomNeedsDBm
			}

			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewDeviceService(client)

				current, err := svc.GetRaw(ctx, mac)
				if err != nil {
					return err
				}

				existing, err := radioPowerFields(current, radio)
				if err != nil {
					return err
				}

				if mode == validate.TxPowerCustom {
					minDBm, maxDBm, err := svc.RadioPowerRange(ctx, mac, radio)
					if err != nil {
						return err
					}

					if err := validate.TxPowerDBm(dbm, minDBm, maxDBm); err != nil {
						return err
					}
				}

				name, _ := current["name"].(string)
				if name == "" {
					name = mac
				}

				desired := map[string]any{"tx_power_mode": mode}
				if mode == validate.TxPowerCustom {
					desired["tx_power"] = dbm
				}

				preview := confirm.FormatDiff(
					"Set transmit power",
					fmt.Sprintf("%s radio on device %q", service.BandLabel(radio), name),
					mac,
					existing,
					desired,
				)

				proceed, err := confirm.New(yes, dryRun).Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				if err := svc.SetTxPower(ctx, mac, radio, mode, dbm); err != nil {
					return err
				}

				fmt.Fprintf(os.Stderr, "Transmit power set to %s on the %s radio of %s.\n",
					mode, service.BandLabel(radio), name)

				return nil
			})
		},
	}

	cmd.Flags().String("mac", "", "MAC address of the access point (required)")
	cmd.Flags().String("band", "", "Band to change: 2g or 5g (required)")
	cmd.Flags().String("mode", "", "Transmit power mode: low, medium, high, auto or custom (required)")
	cmd.Flags().Int("dbm", 0, "Exact transmit power in dBm (required when --mode custom)")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")
	_ = cmd.MarkFlagRequired("mac")
	_ = cmd.MarkFlagRequired("band")
	_ = cmd.MarkFlagRequired("mode")

	return cmd
}

// errCustomNeedsDBm is returned when --mode custom is given without the dBm
// value it takes. Defaulting to 0 dBm would be a silently destructive choice.
var errCustomNeedsDBm = errors.New("--mode custom requires --dbm")

// radioPowerFields pulls the current transmit power of the target radio out of
// a raw device payload so the confirmation diff shows a real before value.
func radioPowerFields(device map[string]any, radio string) (map[string]any, error) {
	entry, err := radioEntry(device, radio)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"tx_power_mode": entry["tx_power_mode"],
		"tx_power":      entry["tx_power"],
	}, nil
}

// radioPreviewFields pulls the current channel of the target radio out of a raw
// device payload so the confirmation diff shows a real before value.
func radioPreviewFields(device map[string]any, radio string) (map[string]any, error) {
	entry, err := radioEntry(device, radio)
	if err != nil {
		return nil, err
	}

	return map[string]any{"channel": entry["channel"]}, nil
}

// radioEntry finds one radio's entry in a raw device payload by band code.
func radioEntry(device map[string]any, radio string) (map[string]any, error) {
	table, ok := device["radio_table"].([]any)
	if !ok || len(table) == 0 {
		return nil, fmt.Errorf("%w", service.ErrNoRadios)
	}

	for _, item := range table {
		entry, ok := item.(map[string]any)
		if !ok {
			continue
		}

		if code, _ := entry["radio"].(string); code != radio {
			continue
		}

		return entry, nil
	}

	return nil, fmt.Errorf("%w: %s", service.ErrRadioNotFound, radio)
}

// warnUnscannedChannels notes on stderr which channels the scan actually
// covered, and flags any zero rows that were never measured.
//
// This exists because the failure it guards against is silent and expensive: a
// channel no radio occupies reports zero neighbours, reads as pristine, and
// invites a channel plan that moves an access point onto the most congested
// channel available. Output goes to stderr so stdout stays pipeable.
func warnUnscannedChannels(usage []service.ChannelUsage, scanned []int) {
	var unscanned []string

	for _, u := range usage {
		if !u.Scanned {
			unscanned = append(unscanned, strconv.Itoa(u.Channel))
		}
	}

	if len(unscanned) == 0 {
		return
	}

	fmt.Fprintf(os.Stderr,
		"Note: neighbours are only visible on channels this site's radios occupy (%s).\n"+
			"Channel %s was not scanned -- its zero count means unmeasured, not clear.\n"+
			"To assess it, move a radio onto it and re-scan.\n",
		formatInts(scanned), strings.Join(unscanned, ", "))
}

// formatInts renders a channel list for the stderr note.
func formatInts(values []int) string {
	if len(values) == 0 {
		return "none"
	}

	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = strconv.Itoa(v)
	}

	return strings.Join(parts, ", ")
}
