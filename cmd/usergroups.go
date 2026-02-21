package cmd

import (
	"context"
	"os"

	"github.com/spf13/cobra"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
	"github.com/AvogadroSG1/unifi-cli/internal/config"
	"github.com/AvogadroSG1/unifi-cli/internal/output"
	"github.com/AvogadroSG1/unifi-cli/internal/service"
)

func newUserGroupsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "usergroups",
		Short: "User group commands",
	}

	cmd.AddCommand(newUserGroupsListCmd())

	return cmd
}

func newUserGroupsListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all user groups",
		RunE: func(_ *cobra.Command, _ []string) error {
			return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
				svc := service.NewUserGroupService(client)

				groups, err := svc.List(ctx)
				if err != nil {
					return err
				}

				return output.NewFormatter(cfg.Output).Format(os.Stdout, groups)
			})
		},
	}
}
