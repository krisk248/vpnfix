package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

const Version = "1.0.0"

var rootCmd = &cobra.Command{
	Use:   "vpnfix [profile]",
	Short: "VPN Network Fixer - Apply profile-based network fixes",
	Long: `VPN Network Fixer is a CLI tool that solves VPN network conflicts
on Windows by applying profile-based network fixes and safely reverting
them on exit.

Usage:
  vpnfix <profile>     Apply network fixes for the specified profile
  vpnfix list          Show available profiles
  vpnfix --help        Show this help message
  vpnfix --version     Show version information`,
	Version: Version,
	Args:    cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			cmd.Help()
			return
		}
		// Profile application will be handled by apply.go
		runApply(args[0])
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.SetVersionTemplate("vpnfix version {{.Version}}\n")
}
