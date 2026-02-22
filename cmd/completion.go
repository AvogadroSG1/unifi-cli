package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

func newCompletionCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "completion",
		Short: "Generate shell completion scripts",
		Long: `Generate shell completion scripts for bash, zsh, or fish.

To load completions:

Bash:
  $ source <(unifi completion bash)

  # To install permanently:
  $ unifi completion bash > /etc/bash_completion.d/unifi

Zsh:
  $ unifi completion zsh > "${fpath[1]}/_unifi"
  # You may need to restart your shell or run: compinit

Fish:
  $ unifi completion fish > ~/.config/fish/completions/unifi.fish`,
	}

	cmd.AddCommand(newCompletionBashCmd())
	cmd.AddCommand(newCompletionZshCmd())
	cmd.AddCommand(newCompletionFishCmd())

	return cmd
}

func newCompletionBashCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "bash",
		Short: "Generate bash completion script",
		Long: `Generate bash completion script.

To load in current session:
  $ source <(unifi completion bash)

To install permanently:
  $ unifi completion bash > /etc/bash_completion.d/unifi`,
		Example: `  # Add to ~/.bashrc
  unifi completion bash >> ~/.bashrc

  # Or source directly
  source <(unifi completion bash)`,
		DisableFlagsInUseLine: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Root().GenBashCompletionV2(os.Stdout, true)
		},
	}
}

func newCompletionZshCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "zsh",
		Short: "Generate zsh completion script",
		Long: `Generate zsh completion script.

To install:
  $ unifi completion zsh > "${fpath[1]}/_unifi"

You may need to restart your shell or run:
  $ compinit`,
		Example: `  # Install to fpath
  unifi completion zsh > "${fpath[1]}/_unifi"

  # Restart shell or run compinit
  compinit`,
		DisableFlagsInUseLine: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Root().GenZshCompletion(os.Stdout)
		},
	}
}

func newCompletionFishCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "fish",
		Short: "Generate fish completion script",
		Long: `Generate fish completion script.

To install:
  $ unifi completion fish > ~/.config/fish/completions/unifi.fish`,
		Example: `  # Install fish completions
  unifi completion fish > ~/.config/fish/completions/unifi.fish`,
		DisableFlagsInUseLine: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Root().GenFishCompletion(os.Stdout, true)
		},
	}
}
