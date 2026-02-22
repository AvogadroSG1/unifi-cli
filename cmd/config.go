package cmd

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/AvogadroSG1/unifi-cli/internal/config"
)

func newConfigCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Configuration management commands",
	}

	cmd.AddCommand(newConfigListProfilesCmd())
	cmd.AddCommand(newConfigCurrentCmd())
	cmd.AddCommand(newConfigUseProfileCmd())

	return cmd
}

func newConfigListProfilesCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list-profiles",
		Short: "Show all profiles from the config file",
		Example: `  # List all configured profiles
  unifi config list-profiles`,
		RunE: func(_ *cobra.Command, _ []string) error {
			profiles, defaultName, err := config.ListProfiles()
			if err != nil {
				return err
			}

			if len(profiles) == 0 {
				fmt.Fprintln(os.Stdout, "No profiles found.")
				return nil
			}

			tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(tw, "NAME\tHOST\tUSERNAME\tSITE\tDEFAULT")

			for name, p := range profiles {
				def := ""
				if name == defaultName {
					def = "*"
				}

				fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", name, p.Host, p.Username, p.Site, def)
			}

			return tw.Flush()
		},
	}
}

func newConfigCurrentCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "current",
		Short: "Show active profile name and resolved settings",
		Example: `  # Show the active profile and resolved settings
  unifi config current`,
		RunE: func(_ *cobra.Command, _ []string) error {
			// Resolve active profile without connecting to controller.
			profileName := cfgViper.GetString("profile")
			source := "flag/env"

			if profileName == "" {
				profiles, defaultName, err := config.ListProfiles()
				if err == nil && defaultName != "" {
					profileName = defaultName
					source = "config (default-profile)"
				}

				if profileName != "" {
					if p, ok := profiles[profileName]; ok {
						tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
						fmt.Fprintf(tw, "Active profile:\t%s (%s)\n", profileName, source)
						fmt.Fprintf(tw, "Host:\t%s\n", p.Host)
						fmt.Fprintf(tw, "Username:\t%s\n", p.Username)
						fmt.Fprintf(tw, "Site:\t%s\n", nonEmpty(p.Site, config.DefaultSite))
						fmt.Fprintf(tw, "Port:\t%d\n", nonZero(p.Port, config.DefaultPort))
						fmt.Fprintf(tw, "Controller type:\t%s\n", nonEmpty(p.ControllerType, "auto"))
						fmt.Fprintf(tw, "Config file:\t%s\n", config.ConfigFilePath())

						return tw.Flush()
					}
				}
			} else {
				profiles, _, err := config.ListProfiles()
				if err == nil {
					if p, ok := profiles[profileName]; ok {
						tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
						fmt.Fprintf(tw, "Active profile:\t%s (%s)\n", profileName, source)
						fmt.Fprintf(tw, "Host:\t%s\n", p.Host)
						fmt.Fprintf(tw, "Username:\t%s\n", p.Username)
						fmt.Fprintf(tw, "Site:\t%s\n", nonEmpty(p.Site, config.DefaultSite))
						fmt.Fprintf(tw, "Port:\t%d\n", nonZero(p.Port, config.DefaultPort))
						fmt.Fprintf(tw, "Controller type:\t%s\n", nonEmpty(p.ControllerType, "auto"))
						fmt.Fprintf(tw, "Config file:\t%s\n", config.ConfigFilePath())

						return tw.Flush()
					}
				}
			}

			if profileName == "" {
				fmt.Fprintln(os.Stdout, "No active profile. Using flags/environment only.")
			} else {
				fmt.Fprintf(os.Stdout, "Active profile: %s (%s)\n", profileName, source)
			}

			fmt.Fprintf(os.Stdout, "Config file: %s\n", config.ConfigFilePath())

			return nil
		},
	}
}

func newConfigUseProfileCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "use-profile [name]",
		Short: "Set the default profile in the config file",
		Example: `  # Switch to a named profile
  unifi config use-profile home

  # Switch to work profile
  unifi config use-profile work`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			name := strings.TrimSpace(args[0])
			if name == "" {
				return errors.New("profile name is required")
			}

			if err := config.SetDefaultProfile(name); err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Default profile set to %q.\n", name)

			return nil
		},
	}
}

func nonEmpty(val, fallback string) string {
	if val == "" {
		return fallback
	}

	return val
}

func nonZero(val, fallback int) int {
	if val == 0 {
		return fallback
	}

	return val
}
