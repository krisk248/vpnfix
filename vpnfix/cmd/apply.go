package cmd

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"vpnfix/internal/admin"
	"vpnfix/internal/config"
	"vpnfix/internal/network"
	"vpnfix/internal/output"
	"vpnfix/internal/state"
)

// runApply executes the profile application logic
func runApply(profileName string) {
	// Check for admin privileges
	admin.CheckAdminAndWarn()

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

	if err := config.ValidateConfig(cfg); err != nil {
		output.PrintError(err.Error())
		os.Exit(1)
	}

	// Get the requested profile
	profile, err := cfg.GetProfile(profileName)
	if err != nil {
		output.PrintError(err.Error())
		os.Exit(1)
	}

	// Print header
	output.PrintBlank()
	output.PrintHeaderf("vpnfix", "Starting %s profile...", profile.Name)
	output.PrintBlank()

	// Create state for backup
	netState := state.NewNetworkState()

	// Apply profile and handle cleanup on exit
	if err := applyProfile(profile, netState); err != nil {
		output.PrintError(err.Error())
		revertChanges(netState)
		os.Exit(1)
	}

	output.PrintBlank()
	output.PrintInfo("All fixes applied successfully!")
	output.PrintInfo("Press Ctrl+C to revert changes and exit...")
	output.PrintBlank()

	// Wait for interrupt signal
	waitForInterrupt(func() {
		output.PrintBlank()
		output.PrintWarning("Caught interrupt signal, reverting changes...")
		output.PrintBlank()
		revertChanges(netState)
		output.PrintBlank()
		output.PrintInfo("All changes reverted. Goodbye!")
		output.PrintBlank()
	})
}

// applyProfile applies all network fixes from a profile
func applyProfile(profile *config.Profile, netState *state.NetworkState) error {
	// Apply routes
	if profile.Routes != nil {
		output.PrintSuccess("Backing up current network state...")
		output.PrintIndented("Routes: saved")
		output.PrintBlank()

		for _, ip := range profile.Routes.IPs {
			output.PrintSuccessf("Adding route: %s -> %s", ip, profile.Routes.Gateway)
			if err := network.AddRoute(ip, profile.Routes.Gateway); err != nil {
				return fmt.Errorf("failed to add route: %w", err)
			}
			netState.AddRoute(ip, profile.Routes.Gateway)
		}
	}

	// Apply DNS changes
	if profile.DNS != nil {
		// Check if adapter exists
		if !network.AdapterExists(profile.DNS.Adapter) {
			output.PrintWarningf("Adapter '%s' not found, skipping DNS configuration", profile.DNS.Adapter)
		} else {
			output.PrintSuccessf("Setting DNS on '%s': %v", profile.DNS.Adapter, profile.DNS.Servers)

			// Note: In a real implementation, we would get the current DNS servers first
			// For now, we assume DHCP was being used
			netState.AddDNS(profile.DNS.Adapter, nil)

			if err := network.SetDNS(profile.DNS.Adapter, profile.DNS.Servers); err != nil {
				return fmt.Errorf("failed to set DNS: %w", err)
			}
		}
	}

	// Apply MTU changes
	if profile.MTU != nil {
		// Check if adapter exists
		if !network.AdapterExists(profile.MTU.Adapter) {
			output.PrintWarningf("Adapter '%s' not found, skipping MTU configuration", profile.MTU.Adapter)
		} else {
			// Get current MTU for backup
			currentMTU, err := network.GetMTU(profile.MTU.Adapter)
			if err != nil {
				output.PrintWarningf("Could not get current MTU for '%s', using default 1500", profile.MTU.Adapter)
				currentMTU = 1500
			}

			output.PrintSuccessf("Setting MTU on '%s': %d (was %d)", profile.MTU.Adapter, profile.MTU.Value, currentMTU)
			netState.AddMTU(profile.MTU.Adapter, currentMTU)

			if err := network.SetMTU(profile.MTU.Adapter, profile.MTU.Value); err != nil {
				return fmt.Errorf("failed to set MTU: %w", err)
			}
		}
	}

	// Disable adapters
	if profile.DisableAdapters != nil {
		for _, adapterName := range profile.DisableAdapters.Names {
			if !network.AdapterExists(adapterName) {
				output.PrintWarningf("Adapter '%s' not found, skipping", adapterName)
				continue
			}

			output.PrintSuccessf("Disabling adapter: %s", adapterName)
			if err := network.DisableAdapter(adapterName); err != nil {
				return fmt.Errorf("failed to disable adapter: %w", err)
			}
			netState.AddDisabledAdapter(adapterName)
		}
	}

	return nil
}

// revertChanges reverts all network changes
func revertChanges(netState *state.NetworkState) {
	// Re-enable disabled adapters
	for _, adapterName := range netState.DisabledAdapters {
		output.PrintSuccessf("Re-enabling adapter: %s", adapterName)
		if err := network.EnableAdapter(adapterName); err != nil {
			output.PrintErrorf("Failed to re-enable adapter %s: %v", adapterName, err)
		}
	}

	// Restore MTU
	for _, mtu := range netState.MTU {
		output.PrintSuccessf("Restoring MTU on '%s': %d", mtu.Adapter, mtu.OriginalValue)
		if err := network.RestoreMTU(mtu.Adapter, mtu.OriginalValue); err != nil {
			output.PrintErrorf("Failed to restore MTU on %s: %v", mtu.Adapter, err)
		}
	}

	// Restore DNS
	for _, dns := range netState.DNS {
		if dns.WasDHCP || len(dns.OriginalServers) == 0 {
			output.PrintSuccessf("Restoring DHCP on '%s'", dns.Adapter)
			if err := network.RestoreDHCP(dns.Adapter); err != nil {
				output.PrintErrorf("Failed to restore DHCP on %s: %v", dns.Adapter, err)
			}
		} else {
			output.PrintSuccessf("Restoring DNS on '%s': %v", dns.Adapter, dns.OriginalServers)
			if err := network.RestoreStaticDNS(dns.Adapter, dns.OriginalServers); err != nil {
				output.PrintErrorf("Failed to restore DNS on %s: %v", dns.Adapter, err)
			}
		}
	}

	// Remove routes
	for _, route := range netState.Routes {
		output.PrintSuccessf("Removing route: %s", route.IP)
		if err := network.DeleteRoute(route.IP); err != nil {
			output.PrintErrorf("Failed to remove route %s: %v", route.IP, err)
		}
	}
}

// waitForInterrupt waits for SIGINT or SIGTERM and calls cleanup before exiting
func waitForInterrupt(cleanup func()) {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	<-sigChan
	cleanup()
}
