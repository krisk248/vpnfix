package state

import (
	"testing"
)

func TestNewNetworkState(t *testing.T) {
	state := NewNetworkState()
	if state == nil {
		t.Fatal("NewNetworkState returned nil")
	}
	if state.Routes == nil {
		t.Error("Routes should be initialized")
	}
	if state.DNS == nil {
		t.Error("DNS should be initialized")
	}
	if state.MTU == nil {
		t.Error("MTU should be initialized")
	}
	if state.DisabledAdapters == nil {
		t.Error("DisabledAdapters should be initialized")
	}
}

func TestAddRoute(t *testing.T) {
	state := NewNetworkState()
	state.AddRoute("192.168.1.100", "192.168.1.1")

	if len(state.Routes) != 1 {
		t.Errorf("Expected 1 route, got %d", len(state.Routes))
	}
	route := state.Routes[0]
	if route.IP != "192.168.1.100" {
		t.Errorf("Expected IP='192.168.1.100', got '%s'", route.IP)
	}
	if route.Gateway != "192.168.1.1" {
		t.Errorf("Expected Gateway='192.168.1.1', got '%s'", route.Gateway)
	}
}

func TestAddDNS(t *testing.T) {
	state := NewNetworkState()
	state.AddDNS("Wi-Fi", []string{"8.8.8.8", "8.8.4.4"})

	if len(state.DNS) != 1 {
		t.Errorf("Expected 1 DNS entry, got %d", len(state.DNS))
	}
	dns := state.DNS[0]
	if dns.Adapter != "Wi-Fi" {
		t.Errorf("Expected Adapter='Wi-Fi', got '%s'", dns.Adapter)
	}
	if len(dns.OriginalServers) != 2 {
		t.Errorf("Expected 2 original servers, got %d", len(dns.OriginalServers))
	}
}

func TestAddMTU(t *testing.T) {
	state := NewNetworkState()
	state.AddMTU("Wi-Fi", 1500)

	if len(state.MTU) != 1 {
		t.Errorf("Expected 1 MTU entry, got %d", len(state.MTU))
	}
	mtu := state.MTU[0]
	if mtu.Adapter != "Wi-Fi" {
		t.Errorf("Expected Adapter='Wi-Fi', got '%s'", mtu.Adapter)
	}
	if mtu.OriginalValue != 1500 {
		t.Errorf("Expected OriginalValue=1500, got %d", mtu.OriginalValue)
	}
}

func TestAddDisabledAdapter(t *testing.T) {
	state := NewNetworkState()
	state.AddDisabledAdapter("VMware Network Adapter VMnet1")

	if len(state.DisabledAdapters) != 1 {
		t.Errorf("Expected 1 disabled adapter, got %d", len(state.DisabledAdapters))
	}
	if state.DisabledAdapters[0] != "VMware Network Adapter VMnet1" {
		t.Errorf("Expected adapter name to match")
	}
}

func TestHasChanges(t *testing.T) {
	state := NewNetworkState()
	if state.HasChanges() {
		t.Error("New state should have no changes")
	}

	state.AddRoute("192.168.1.100", "192.168.1.1")
	if !state.HasChanges() {
		t.Error("State with route should have changes")
	}
}

func TestHasChangesWithDNS(t *testing.T) {
	state := NewNetworkState()
	state.AddDNS("Wi-Fi", []string{"8.8.8.8"})
	if !state.HasChanges() {
		t.Error("State with DNS should have changes")
	}
}

func TestHasChangesWithMTU(t *testing.T) {
	state := NewNetworkState()
	state.AddMTU("Wi-Fi", 1500)
	if !state.HasChanges() {
		t.Error("State with MTU should have changes")
	}
}

func TestHasChangesWithDisabledAdapter(t *testing.T) {
	state := NewNetworkState()
	state.AddDisabledAdapter("VMnet1")
	if !state.HasChanges() {
		t.Error("State with disabled adapter should have changes")
	}
}

func TestRouteBackup(t *testing.T) {
	backup := RouteBackup{
		IP:      "192.168.1.100",
		Gateway: "192.168.1.1",
	}
	if backup.IP != "192.168.1.100" {
		t.Errorf("Expected IP='192.168.1.100', got '%s'", backup.IP)
	}
}

func TestDNSBackup(t *testing.T) {
	backup := DNSBackup{
		Adapter:         "Wi-Fi",
		OriginalServers: []string{"1.1.1.1"},
		WasDHCP:         true,
	}
	if backup.Adapter != "Wi-Fi" {
		t.Errorf("Expected Adapter='Wi-Fi', got '%s'", backup.Adapter)
	}
	if !backup.WasDHCP {
		t.Error("Expected WasDHCP to be true")
	}
}

func TestMTUBackup(t *testing.T) {
	backup := MTUBackup{
		Adapter:       "Wi-Fi",
		OriginalValue: 1500,
	}
	if backup.OriginalValue != 1500 {
		t.Errorf("Expected OriginalValue=1500, got %d", backup.OriginalValue)
	}
}

func TestClear(t *testing.T) {
	state := NewNetworkState()
	state.AddRoute("192.168.1.100", "192.168.1.1")
	state.AddDNS("Wi-Fi", []string{"8.8.8.8"})
	state.AddMTU("Wi-Fi", 1500)
	state.AddDisabledAdapter("VMnet1")

	if !state.HasChanges() {
		t.Error("State should have changes before clear")
	}

	state.Clear()

	if state.HasChanges() {
		t.Error("State should have no changes after clear")
	}
}
