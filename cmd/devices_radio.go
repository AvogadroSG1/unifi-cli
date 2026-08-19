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
but it is a 0-100 quality score rather than dBm, so it is not surfaced.`,
		Example: `  # All neighbouring APs, strongest first
  unifi devices neighbors

  # Only 2.4 GHz, with a per-channel summary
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

					return formatOutput(cmd, cfg, service.SummariseChannels(neighbors, always))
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

// radioPreviewFields pulls the current channel of the target radio out of a raw
// device payload so the confirmation diff shows a real before value.
func radioPreviewFields(device map[string]any, radio string) (map[string]any, error) {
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

		return map[string]any{"channel": entry["channel"]}, nil
	}

	return nil, fmt.Errorf("%w: %s", service.ErrRadioNotFound, radio)
}
