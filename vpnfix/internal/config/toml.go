package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/BurntSushi/toml"
)

// Config represents the top-level configuration
type Config struct {
	Profiles map[string]*Profile
}

// Profile represents a VPN fix profile
type Profile struct {
	Name            string          `toml:"name"`
	Description     string          `toml:"description"`
	Routes          *RoutesConfig   `toml:"routes"`
	DNS             *DNSConfig      `toml:"dns"`
	MTU             *MTUConfig      `toml:"mtu"`
	DisableAdapters *AdaptersConfig `toml:"disable_adapters"`
}

// RoutesConfig holds route-related settings
type RoutesConfig struct {
	Gateway string   `toml:"gateway"`
	IPs     []string `toml:"ips"`
}

// DNSConfig holds DNS-related settings
type DNSConfig struct {
	Adapter string   `toml:"adapter"`
	Servers []string `toml:"servers"`
}

// MTUConfig holds MTU-related settings
type MTUConfig struct {
	Adapter string `toml:"adapter"`
	Value   int    `toml:"value"`
}

// AdaptersConfig holds adapter enable/disable settings
type AdaptersConfig struct {
	Names []string `toml:"names"`
}

// LoadConfig loads and parses a TOML configuration file
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Parse TOML into a map first
	var rawConfig map[string]*Profile
	if _, err := toml.Decode(string(data), &rawConfig); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	cfg := &Config{
		Profiles: rawConfig,
	}

	return cfg, nil
}

// FindConfigPath searches for vpnfix.toml in standard locations
func FindConfigPath() (string, error) {
	// Get executable directory
	exe, err := os.Executable()
	if err == nil {
		exeDir := filepath.Dir(exe)
		configPath := filepath.Join(exeDir, "vpnfix.toml")
		if _, err := os.Stat(configPath); err == nil {
			return configPath, nil
		}
	}

	// Check current directory
	cwd, err := os.Getwd()
	if err == nil {
		configPath := filepath.Join(cwd, "vpnfix.toml")
		if _, err := os.Stat(configPath); err == nil {
			return configPath, nil
		}
	}

	return "", fmt.Errorf("configuration file not found. Please create vpnfix.toml in the same directory as vpnfix.exe")
}

// FindConfigPathInDir searches for vpnfix.toml in a specific directory
func FindConfigPathInDir(dir string) (string, error) {
	configPath := filepath.Join(dir, "vpnfix.toml")
	if _, err := os.Stat(configPath); err == nil {
		return configPath, nil
	}
	return "", fmt.Errorf("configuration file not found in %s", dir)
}

// ValidateConfig validates the configuration
func ValidateConfig(cfg *Config) error {
	if len(cfg.Profiles) == 0 {
		return fmt.Errorf("no profiles defined in configuration")
	}

	for name, profile := range cfg.Profiles {
		if profile.Name == "" {
			return fmt.Errorf("profile '%s' is missing required 'name' field", name)
		}

		// Validate routes if present
		if profile.Routes != nil {
			if profile.Routes.Gateway == "" {
				return fmt.Errorf("profile '%s': routes section requires 'gateway' field", name)
			}
			if len(profile.Routes.IPs) == 0 {
				return fmt.Errorf("profile '%s': routes section requires at least one IP in 'ips' field", name)
			}
		}

		// Validate DNS if present
		if profile.DNS != nil {
			if profile.DNS.Adapter == "" {
				return fmt.Errorf("profile '%s': dns section requires 'adapter' field", name)
			}
			if len(profile.DNS.Servers) == 0 {
				return fmt.Errorf("profile '%s': dns section requires at least one server in 'servers' field", name)
			}
		}

		// Validate MTU if present
		if profile.MTU != nil {
			if profile.MTU.Adapter == "" {
				return fmt.Errorf("profile '%s': mtu section requires 'adapter' field", name)
			}
			if profile.MTU.Value <= 0 || profile.MTU.Value > 9000 {
				return fmt.Errorf("profile '%s': mtu value must be between 1 and 9000", name)
			}
		}

		// Validate disable_adapters if present
		if profile.DisableAdapters != nil {
			if len(profile.DisableAdapters.Names) == 0 {
				return fmt.Errorf("profile '%s': disable_adapters section requires at least one adapter name", name)
			}
		}
	}

	return nil
}

// GetProfile retrieves a profile by name
func (c *Config) GetProfile(name string) (*Profile, error) {
	profile, ok := c.Profiles[name]
	if !ok {
		available := c.ListProfiles()
		return nil, fmt.Errorf("profile '%s' not found. Available profiles: %v", name, available)
	}
	return profile, nil
}

// ListProfiles returns a sorted list of profile names
func (c *Config) ListProfiles() []string {
	names := make([]string, 0, len(c.Profiles))
	for name := range c.Profiles {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
