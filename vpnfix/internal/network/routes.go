package network

import (
	"fmt"
)

// AddRoute adds a static route for a specific IP through a gateway
// Windows command: route add <ip> mask 255.255.255.255 <gateway>
func AddRoute(ip, gateway string) error {
	if ip == "" {
		return fmt.Errorf("IP address cannot be empty")
	}
	if gateway == "" {
		return fmt.Errorf("gateway cannot be empty")
	}

	_, err := executor.Execute("route", "add", ip, "mask", "255.255.255.255", gateway)
	if err != nil {
		return fmt.Errorf("failed to add route %s -> %s: %w", ip, gateway, err)
	}
	return nil
}

// DeleteRoute removes a static route for a specific IP
// Windows command: route delete <ip>
func DeleteRoute(ip string) error {
	if ip == "" {
		return fmt.Errorf("IP address cannot be empty")
	}

	_, err := executor.Execute("route", "delete", ip)
	if err != nil {
		return fmt.Errorf("failed to delete route %s: %w", ip, err)
	}
	return nil
}
