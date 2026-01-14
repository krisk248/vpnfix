package network

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// SetMTU sets the MTU value for an adapter
// Windows command: netsh interface ipv4 set subinterface "<adapter>" mtu=<value> store=persistent
func SetMTU(adapter string, mtu int) error {
	if adapter == "" {
		return fmt.Errorf("adapter name cannot be empty")
	}
	if mtu <= 0 || mtu > 9000 {
		return fmt.Errorf("MTU value must be between 1 and 9000")
	}

	_, err := executor.Execute("netsh", "interface", "ipv4", "set", "subinterface",
		adapter, fmt.Sprintf("mtu=%d", mtu), "store=persistent")
	if err != nil {
		return fmt.Errorf("failed to set MTU on %s: %w", adapter, err)
	}

	return nil
}

// RestoreMTU restores the original MTU value for an adapter
func RestoreMTU(adapter string, originalMTU int) error {
	return SetMTU(adapter, originalMTU)
}

// GetMTU retrieves the current MTU value for an adapter
// Windows command: netsh interface ipv4 show subinterfaces
func GetMTU(adapter string) (int, error) {
	if adapter == "" {
		return 0, fmt.Errorf("adapter name cannot be empty")
	}

	output, err := executor.Execute("netsh", "interface", "ipv4", "show", "subinterfaces")
	if err != nil {
		return 0, fmt.Errorf("failed to get MTU for %s: %w", adapter, err)
	}

	// Parse the output to find the adapter's MTU
	// Output format:
	//    MTU  MediaSenseState   Bytes In  Bytes Out  Interface
	// ------  ---------------  ---------  ---------  -------------
	//   1500                1  123456789   12345678  Wi-Fi
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.Contains(line, adapter) {
			// Extract MTU from the beginning of the line
			fields := strings.Fields(line)
			if len(fields) >= 1 {
				// Try to parse the first field as MTU
				mtu, err := strconv.Atoi(fields[0])
				if err == nil && mtu > 0 {
					return mtu, nil
				}
			}
			// Try regex as fallback
			re := regexp.MustCompile(`^\s*(\d+)`)
			matches := re.FindStringSubmatch(line)
			if len(matches) >= 2 {
				mtu, err := strconv.Atoi(matches[1])
				if err == nil {
					return mtu, nil
				}
			}
		}
	}

	return 0, fmt.Errorf("adapter '%s' not found or MTU could not be determined", adapter)
}
