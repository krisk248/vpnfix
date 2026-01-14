package cmd

import (
	"bytes"
	"strings"
	"testing"

	"vpnfix/internal/config"
	"vpnfix/internal/output"
)

func TestFormatProfileList(t *testing.T) {
	var buf bytes.Buffer
	output.SetWriter(&buf)
	defer output.ResetWriter()

	cfg := &config.Config{
		Profiles: map[string]*config.Profile{
			"forti": {
				Name:        "Office FortiClient VPN",
				Description: "Fix subnet conflict with home network",
			},
			"cisco": {
				Name:        "Cisco AnyConnect VPN",
				Description: "Fix connection issues on home WiFi",
			},
		},
	}

	formatProfileList(cfg)

	result := buf.String()

	// Check that profile names appear
	if !strings.Contains(result, "forti") {
		t.Error("Expected output to contain 'forti'")
	}
	if !strings.Contains(result, "cisco") {
		t.Error("Expected output to contain 'cisco'")
	}

	// Check that profile descriptions appear
	if !strings.Contains(result, "Office FortiClient VPN") {
		t.Error("Expected output to contain profile name")
	}
	if !strings.Contains(result, "Cisco AnyConnect VPN") {
		t.Error("Expected output to contain profile name")
	}
}

func TestFormatProfileListEmpty(t *testing.T) {
	var buf bytes.Buffer
	output.SetWriter(&buf)
	defer output.ResetWriter()

	cfg := &config.Config{
		Profiles: map[string]*config.Profile{},
	}

	formatProfileList(cfg)

	result := buf.String()
	if !strings.Contains(result, "No profiles") {
		t.Errorf("Expected 'No profiles' message, got: %s", result)
	}
}
