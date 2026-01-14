package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	// Create a temporary config file
	content := `
[forti]
name = "Office FortiClient VPN"
description = "Fix subnet conflict with home network"

  [forti.routes]
  gateway = "192.168.1.203"
  ips = ["192.168.1.133", "192.168.1.134"]

[cisco]
name = "Cisco AnyConnect VPN"
description = "Fix connection issues on home WiFi"

  [cisco.dns]
  adapter = "Wi-Fi"
  servers = ["8.8.8.8", "8.8.4.4"]

  [cisco.mtu]
  adapter = "Wi-Fi"
  value = 1400

  [cisco.disable_adapters]
  names = ["VMware Network Adapter VMnet1"]
`
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "vpnfix.toml")
	err := os.WriteFile(configPath, []byte(content), 0644)
	if err != nil {
		t.Fatalf("Failed to create temp config: %v", err)
	}

	cfg, err := LoadConfig(configPath)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	// Test forti profile
	forti, ok := cfg.Profiles["forti"]
	if !ok {
		t.Fatal("Expected 'forti' profile to exist")
	}
	if forti.Name != "Office FortiClient VPN" {
		t.Errorf("Expected forti.Name='Office FortiClient VPN', got '%s'", forti.Name)
	}
	if forti.Routes == nil {
		t.Fatal("Expected forti.Routes to exist")
	}
	if forti.Routes.Gateway != "192.168.1.203" {
		t.Errorf("Expected gateway='192.168.1.203', got '%s'", forti.Routes.Gateway)
	}
	if len(forti.Routes.IPs) != 2 {
		t.Errorf("Expected 2 IPs, got %d", len(forti.Routes.IPs))
	}

	// Test cisco profile
	cisco, ok := cfg.Profiles["cisco"]
	if !ok {
		t.Fatal("Expected 'cisco' profile to exist")
	}
	if cisco.DNS == nil {
		t.Fatal("Expected cisco.DNS to exist")
	}
	if cisco.DNS.Adapter != "Wi-Fi" {
		t.Errorf("Expected DNS adapter='Wi-Fi', got '%s'", cisco.DNS.Adapter)
	}
	if len(cisco.DNS.Servers) != 2 {
		t.Errorf("Expected 2 DNS servers, got %d", len(cisco.DNS.Servers))
	}
	if cisco.MTU == nil {
		t.Fatal("Expected cisco.MTU to exist")
	}
	if cisco.MTU.Value != 1400 {
		t.Errorf("Expected MTU value=1400, got %d", cisco.MTU.Value)
	}
	if cisco.DisableAdapters == nil {
		t.Fatal("Expected cisco.DisableAdapters to exist")
	}
	if len(cisco.DisableAdapters.Names) != 1 {
		t.Errorf("Expected 1 adapter to disable, got %d", len(cisco.DisableAdapters.Names))
	}
}

func TestLoadConfigFileNotFound(t *testing.T) {
	_, err := LoadConfig("/nonexistent/path/vpnfix.toml")
	if err == nil {
		t.Error("Expected error for nonexistent file")
	}
}

func TestLoadConfigInvalidTOML(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "vpnfix.toml")
	err := os.WriteFile(configPath, []byte("invalid toml [[["), 0644)
	if err != nil {
		t.Fatalf("Failed to create temp config: %v", err)
	}

	_, err = LoadConfig(configPath)
	if err == nil {
		t.Error("Expected error for invalid TOML")
	}
}

func TestFindConfigPath(t *testing.T) {
	// Create a temp directory with config
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "vpnfix.toml")
	err := os.WriteFile(configPath, []byte("[test]\nname = \"test\""), 0644)
	if err != nil {
		t.Fatalf("Failed to create temp config: %v", err)
	}

	// Test finding config in specific directory
	found, err := FindConfigPathInDir(tmpDir)
	if err != nil {
		t.Fatalf("FindConfigPathInDir failed: %v", err)
	}
	if found != configPath {
		t.Errorf("Expected '%s', got '%s'", configPath, found)
	}
}

func TestFindConfigPathNotFound(t *testing.T) {
	tmpDir := t.TempDir()
	_, err := FindConfigPathInDir(tmpDir)
	if err == nil {
		t.Error("Expected error when config not found")
	}
}

func TestValidateConfig(t *testing.T) {
	cfg := &Config{
		Profiles: map[string]*Profile{
			"test": {
				Name:        "Test Profile",
				Description: "A test profile",
				Routes: &RoutesConfig{
					Gateway: "192.168.1.1",
					IPs:     []string{"10.0.0.1"},
				},
			},
		},
	}

	err := ValidateConfig(cfg)
	if err != nil {
		t.Errorf("ValidateConfig failed: %v", err)
	}
}

func TestValidateConfigEmpty(t *testing.T) {
	cfg := &Config{
		Profiles: map[string]*Profile{},
	}

	err := ValidateConfig(cfg)
	if err == nil {
		t.Error("Expected error for empty config")
	}
}

func TestValidateConfigMissingName(t *testing.T) {
	cfg := &Config{
		Profiles: map[string]*Profile{
			"test": {
				Name: "", // Missing name
			},
		},
	}

	err := ValidateConfig(cfg)
	if err == nil {
		t.Error("Expected error for missing profile name")
	}
}

func TestValidateConfigRoutesNoGateway(t *testing.T) {
	cfg := &Config{
		Profiles: map[string]*Profile{
			"test": {
				Name: "Test",
				Routes: &RoutesConfig{
					Gateway: "", // Missing gateway
					IPs:     []string{"10.0.0.1"},
				},
			},
		},
	}

	err := ValidateConfig(cfg)
	if err == nil {
		t.Error("Expected error for routes without gateway")
	}
}

func TestValidateConfigRoutesNoIPs(t *testing.T) {
	cfg := &Config{
		Profiles: map[string]*Profile{
			"test": {
				Name: "Test",
				Routes: &RoutesConfig{
					Gateway: "192.168.1.1",
					IPs:     []string{}, // No IPs
				},
			},
		},
	}

	err := ValidateConfig(cfg)
	if err == nil {
		t.Error("Expected error for routes without IPs")
	}
}

func TestGetProfile(t *testing.T) {
	cfg := &Config{
		Profiles: map[string]*Profile{
			"test": {
				Name: "Test Profile",
			},
		},
	}

	profile, err := cfg.GetProfile("test")
	if err != nil {
		t.Fatalf("GetProfile failed: %v", err)
	}
	if profile.Name != "Test Profile" {
		t.Errorf("Expected 'Test Profile', got '%s'", profile.Name)
	}
}

func TestGetProfileNotFound(t *testing.T) {
	cfg := &Config{
		Profiles: map[string]*Profile{},
	}

	_, err := cfg.GetProfile("nonexistent")
	if err == nil {
		t.Error("Expected error for nonexistent profile")
	}
}

func TestListProfiles(t *testing.T) {
	cfg := &Config{
		Profiles: map[string]*Profile{
			"alpha": {Name: "Alpha Profile"},
			"beta":  {Name: "Beta Profile"},
		},
	}

	profiles := cfg.ListProfiles()
	if len(profiles) != 2 {
		t.Errorf("Expected 2 profiles, got %d", len(profiles))
	}
}
