package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	// Build-time variables set via ldflags.
	version   = "dev"
	commit    = "unknown"
	buildDate = "unknown"

	cfgViper = viper.New()
)

func newRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "unifi",
		Short: "UniFi Network CLI",
		Long:  "A command-line interface for managing UniFi Network controllers.",
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			return bindFlags(cmd)
		},
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	addGlobalFlags(rootCmd)
	registerSubcommands(rootCmd)

	return rootCmd
}

// Execute is the entry point called from main.
func Execute() error {
	rootCmd := newRootCmd()

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)

		return err
	}

	return nil
}

func addGlobalFlags(cmd *cobra.Command) {
	pf := cmd.PersistentFlags()

	pf.String("host", "", "UniFi controller hostname or IP")
	pf.String("username", "", "UniFi controller username")
	pf.String("password", "", "UniFi controller password")
	pf.Int("port", 0, "UniFi controller port (default 443)")
	pf.String("site", "", "UniFi site name (default \"default\")")
	pf.Bool("verify-ssl", false, "Verify SSL certificates")
	pf.String("controller-type", "", "Controller type: auto, proxy, direct")
	pf.StringP("output", "o", "", "Output format: table, json, yaml (default table)")
	pf.BoolP("verbose", "v", false, "Enable verbose output")
	pf.Int("timeout", 0, "HTTP timeout in seconds (default 30)")
	pf.String("profile", "", "Config profile name to use")
}

func bindFlags(cmd *cobra.Command) error {
	flagBindings := map[string]string{
		"host":            "host",
		"username":        "username",
		"password":        "password",
		"port":            "port",
		"site":            "site",
		"verify-ssl":      "verify_ssl",
		"controller-type": "controller_type",
		"output":          "output",
		"verbose":         "verbose",
		"timeout":         "timeout",
		"profile":         "profile",
	}

	for flag, viperKey := range flagBindings {
		if cmd.Flags().Changed(flag) {
			cfgViper.Set(viperKey, cmd.Flags().Lookup(flag).Value.String())
		}
	}

	return nil
}

func registerSubcommands(rootCmd *cobra.Command) {
	rootCmd.AddCommand(newVersionCmd())
	rootCmd.AddCommand(newSystemCmd())
	rootCmd.AddCommand(newUserGroupsCmd())
	rootCmd.AddCommand(newHotspotCmd())
	rootCmd.AddCommand(newPortForwardsCmd())
	rootCmd.AddCommand(newNetworksCmd())
	rootCmd.AddCommand(newWLANsCmd())
	rootCmd.AddCommand(newRoutesCmd())
	rootCmd.AddCommand(newClientsCmd())
	rootCmd.AddCommand(newDevicesCmd())
	rootCmd.AddCommand(newQoSCmd())
	rootCmd.AddCommand(newTrafficRoutesCmd())
	rootCmd.AddCommand(newFirewallCmd())
	rootCmd.AddCommand(newEventsCmd())
	rootCmd.AddCommand(newVPNCmd())
	rootCmd.AddCommand(newConfigCmd())
	rootCmd.AddCommand(newCompletionCmd())
	rootCmd.AddCommand(newDocsCmd())
}
