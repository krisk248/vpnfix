package network

import (
	"fmt"
	"strings"
)

// DisableAdapter disables a network adapter
// Windows command: netsh interface set interface "<adapter>" admin=disabled
func DisableAdapter(name string) error {
	if name == "" {
		return fmt.Errorf("adapter name cannot be empty")
	}

	_, err := executor.Execute("netsh", "interface", "set", "interface", name, "admin=disabled")
	if err != nil {
		return fmt.Errorf("failed to disable adapter %s: %w", name, err)
	}

	return nil
}

// EnableAdapter enables a network adapter
// Windows command: netsh interface set interface "<adapter>" admin=enabled
func EnableAdapter(name string) error {
	if name == "" {
		return fmt.Errorf("adapter name cannot be empty")
	}

	_, err := executor.Execute("netsh", "interface", "set", "interface", name, "admin=enabled")
	if err != nil {
		return fmt.Errorf("failed to enable adapter %s: %w", name, err)
	}

	return nil
}

// AdapterExists checks if a network adapter exists
// Windows command: netsh interface show interface
func AdapterExists(name string) bool {
	if name == "" {
		return false
	}

	output, err := executor.Execute("netsh", "interface", "show", "interface")
	if err != nil {
		return false
	}

	// Check if the adapter name appears in the output
	return strings.Contains(output, name)
}
