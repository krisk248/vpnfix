package network

import (
	"fmt"
)

// SetDNS sets static DNS servers for an adapter
// Windows command: netsh interface ipv4 set dnsservers "<adapter>" static <primary> primary
// For additional servers: netsh interface ipv4 add dnsservers "<adapter>" <server> index=<n>
func SetDNS(adapter string, servers []string) error {
	if adapter == "" {
		return fmt.Errorf("adapter name cannot be empty")
	}
	if len(servers) == 0 {
		return fmt.Errorf("at least one DNS server is required")
	}

	// Set primary DNS server
	_, err := executor.Execute("netsh", "interface", "ipv4", "set", "dnsservers",
		adapter, "static", servers[0], "primary")
	if err != nil {
		return fmt.Errorf("failed to set primary DNS server on %s: %w", adapter, err)
	}

	// Add additional DNS servers
	for i := 1; i < len(servers); i++ {
		_, err := executor.Execute("netsh", "interface", "ipv4", "add", "dnsservers",
			adapter, servers[i], fmt.Sprintf("index=%d", i+1))
		if err != nil {
			return fmt.Errorf("failed to add DNS server %s on %s: %w", servers[i], adapter, err)
		}
	}

	return nil
}

// RestoreDHCP restores DHCP for DNS on an adapter
// Windows command: netsh interface ipv4 set dnsservers "<adapter>" dhcp
func RestoreDHCP(adapter string) error {
	if adapter == "" {
		return fmt.Errorf("adapter name cannot be empty")
	}

	_, err := executor.Execute("netsh", "interface", "ipv4", "set", "dnsservers",
		adapter, "dhcp")
	if err != nil {
		return fmt.Errorf("failed to restore DHCP on %s: %w", adapter, err)
	}

	return nil
}

// RestoreStaticDNS restores previously configured static DNS servers
func RestoreStaticDNS(adapter string, servers []string) error {
	if adapter == "" {
		return fmt.Errorf("adapter name cannot be empty")
	}
	if len(servers) == 0 {
		// If no servers were configured, restore DHCP
		return RestoreDHCP(adapter)
	}

	return SetDNS(adapter, servers)
}
