package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"vpnfix/internal/config"
	"vpnfix/internal/output"
)

// Alias for formatted string creation
var sprintf = fmt.Sprintf

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List available VPN profiles",
	Long:  `Display all available VPN profiles from the configuration file.`,
	Run: func(cmd *cobra.Command, args []string) {
		runList()
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}

func runList() {
	// Load configuration
	configPath, err := config.FindConfigPath()
	if err != nil {
		output.PrintError(err.Error())
		os.Exit(1)
	}

	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		output.PrintError(err.Error())
		os.Exit(1)
	}

	formatProfileList(cfg)
}

// formatProfileList prints all available profiles
func formatProfileList(cfg *config.Config) {
	if len(cfg.Profiles) == 0 {
		output.PrintWarning("No profiles found in configuration.")
		return
	}

	output.PrintBlank()
	output.PrintInfo("Available profiles:")
	output.PrintBlank()

	profileNames := cfg.ListProfiles()
	for _, name := range profileNames {
		profile := cfg.Profiles[name]
		output.Printf("  %s", name)
		output.PrintIndentedf("    Name: %s", profile.Name)
		if profile.Description != "" {
			output.PrintIndentedf("    Description: %s", profile.Description)
		}

		// Show what the profile configures
		var features []string
		if profile.Routes != nil {
			features = append(features, sprintf("%d routes", len(profile.Routes.IPs)))
		}
		if profile.DNS != nil {
			features = append(features, "DNS")
		}
		if profile.MTU != nil {
			features = append(features, "MTU")
		}
		if profile.DisableAdapters != nil {
			features = append(features, sprintf("%d adapters disabled", len(profile.DisableAdapters.Names)))
		}

		if len(features) > 0 {
			output.PrintIndentedf("    Configures: %v", features)
		}
		output.PrintBlank()
	}

	output.PrintInfof("Usage: vpnfix <profile-name>")
	output.PrintBlank()
}
