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
	"github.com/AvogadroSG1/unifi-cli/internal/service"
	"github.com/AvogadroSG1/unifi-cli/internal/validate"
)

func newHotspotCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "hotspot",
		Short: "Hotspot voucher commands",
	}

	cmd.AddCommand(newHotspotVouchersCmd())
	cmd.AddCommand(newHotspotCreateVoucherCmd())
	cmd.AddCommand(newHotspotRevokeVoucherCmd())

	return cmd
}

func newHotspotVouchersCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "vouchers",
		Short: "List hotspot vouchers",
		Example: `  # List all vouchers
  unifi hotspot vouchers

  # Filter by note
  unifi hotspot vouchers --filter note=event

  # Output as JSON
  unifi hotspot vouchers --output json`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewHotspotService(client)

				vouchers, err := svc.ListVouchers(ctx)
				if err != nil {
					return err
				}

				return formatOutput(cmd, cfg, vouchers)
			})
		},
	}

	addFilterFlag(cmd)

	return cmd
}

func newHotspotCreateVoucherCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create-voucher",
		Short: "Create hotspot vouchers",
		Example: `  # Create a single voucher valid for 24 hours
  unifi hotspot create-voucher --expire-minutes 1440

  # Create 5 vouchers with a note
  unifi hotspot create-voucher --expire-minutes 60 --count 5 --note "Conference guests"

  # Create with bandwidth limits
  unifi hotspot create-voucher --expire-minutes 120 --up 1024 --down 2048 --yes`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			expireMinutes, _ := cmd.Flags().GetInt("expire-minutes")
			count, _ := cmd.Flags().GetInt("count")
			quota, _ := cmd.Flags().GetInt("quota")
			note, _ := cmd.Flags().GetString("note")
			up, _ := cmd.Flags().GetInt("up")
			down, _ := cmd.Flags().GetInt("down")
			bytes, _ := cmd.Flags().GetInt("bytes")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewHotspotService(client)

				details := map[string]string{
					"Count":          strconv.Itoa(count),
					"Expire minutes": strconv.Itoa(expireMinutes),
				}

				if quota > 0 {
					details["Quota"] = strconv.Itoa(quota)
				}

				if note != "" {
					details["Note"] = note
				}

				preview := confirm.FormatAction("Create", "voucher(s)", "", details)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				if err := svc.CreateVoucher(ctx, service.CreateVoucherParams{
					ExpireMinutes: expireMinutes,
					Count:         count,
					Quota:         quota,
					Note:          note,
					Up:            up,
					Down:          down,
					Bytes:         bytes,
				}); err != nil {
					return err
				}

				fmt.Fprintf(os.Stderr, "%d voucher(s) created successfully.\n", count)

				return nil
			})
		},
	}

	cmd.Flags().Int("expire-minutes", 0, "Voucher expiration in minutes (required)")
	_ = cmd.MarkFlagRequired("expire-minutes")
	cmd.Flags().Int("count", 1, "Number of vouchers to create")
	cmd.Flags().Int("quota", 0, "Usage quota (0 = unlimited)")
	cmd.Flags().String("note", "", "Voucher note")
	cmd.Flags().Int("up", 0, "Upload bandwidth limit in Kbps")
	cmd.Flags().Int("down", 0, "Download bandwidth limit in Kbps")
	cmd.Flags().Int("bytes", 0, "Data transfer limit in MB")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}

func newHotspotRevokeVoucherCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "revoke-voucher",
		Short: "Revoke a voucher by ID",
		Example: `  # Revoke a voucher
  unifi hotspot revoke-voucher --id abc123

  # Skip confirmation
  unifi hotspot revoke-voucher --id abc123 --yes`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			id, _ := cmd.Flags().GetString("id")
			yes, _ := cmd.Flags().GetBool("yes")
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			if err := validate.Required("id", id); err != nil {
				return err
			}

			return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
				svc := service.NewHotspotService(client)

				preview := confirm.FormatAction("Revoke", "voucher", id, nil)
				p := confirm.New(yes, dryRun)

				proceed, err := p.Confirm(preview)
				if err != nil {
					return err
				}

				if !proceed {
					return nil
				}

				if err := svc.RevokeVoucher(ctx, id); err != nil {
					return err
				}

				fmt.Fprintln(os.Stderr, "Voucher revoked successfully.")

				return nil
			})
		},
	}

	cmd.Flags().String("id", "", "Voucher ID to revoke (required)")
	_ = cmd.MarkFlagRequired("id")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

	return cmd
}
