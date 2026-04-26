package cmd

import "github.com/spf13/cobra"

func rootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "clamp",
		Short: "clamp resources for a command.",
	}
	return cmd
}

// Execute executes the root command.
func Execute() {
	cobra.CheckErr(rootCmd().Execute())
}