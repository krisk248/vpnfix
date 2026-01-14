package network

import (
	"errors"
	"strings"
	"testing"
)

func TestSetDNS(t *testing.T) {
	mock := &MockCommandExecutor{
		ExecuteFunc: func(name string, args ...string) (string, error) {
			return "OK!", nil
		},
	}
	SetExecutor(mock)
	defer ResetExecutor()

	err := SetDNS("Wi-Fi", []string{"8.8.8.8", "8.8.4.4"})
	if err != nil {
		t.Errorf("SetDNS failed: %v", err)
	}

	// Should have at least 2 calls: primary DNS and secondary DNS
	if len(mock.Calls) < 2 {
		t.Fatalf("Expected at least 2 calls, got %d", len(mock.Calls))
	}

	// Verify netsh command is used
	for _, call := range mock.Calls {
		if call[0] != "netsh" {
			t.Errorf("Expected 'netsh' command, got '%s'", call[0])
		}
	}
}

func TestSetDNSSingleServer(t *testing.T) {
	mock := &MockCommandExecutor{
		ExecuteFunc: func(name string, args ...string) (string, error) {
			return "OK!", nil
		},
	}
	SetExecutor(mock)
	defer ResetExecutor()

	err := SetDNS("Wi-Fi", []string{"8.8.8.8"})
	if err != nil {
		t.Errorf("SetDNS failed: %v", err)
	}

	// Should have 1 call for primary DNS
	if len(mock.Calls) != 1 {
		t.Fatalf("Expected 1 call, got %d", len(mock.Calls))
	}
}

func TestSetDNSError(t *testing.T) {
	mock := &MockCommandExecutor{
		ExecuteFunc: func(name string, args ...string) (string, error) {
			return "", errors.New("netsh failed")
		},
	}
	SetExecutor(mock)
	defer ResetExecutor()

	err := SetDNS("Wi-Fi", []string{"8.8.8.8"})
	if err == nil {
		t.Error("Expected error from SetDNS")
	}
}

func TestSetDNSValidation(t *testing.T) {
	mock := &MockCommandExecutor{}
	SetExecutor(mock)
	defer ResetExecutor()

	// Empty adapter should fail
	err := SetDNS("", []string{"8.8.8.8"})
	if err == nil {
		t.Error("Expected error for empty adapter")
	}

	// Empty servers should fail
	err = SetDNS("Wi-Fi", []string{})
	if err == nil {
		t.Error("Expected error for empty servers")
	}

	// Nil servers should fail
	err = SetDNS("Wi-Fi", nil)
	if err == nil {
		t.Error("Expected error for nil servers")
	}
}

func TestRestoreDHCP(t *testing.T) {
	mock := &MockCommandExecutor{
		ExecuteFunc: func(name string, args ...string) (string, error) {
			return "OK!", nil
		},
	}
	SetExecutor(mock)
	defer ResetExecutor()

	err := RestoreDHCP("Wi-Fi")
	if err != nil {
		t.Errorf("RestoreDHCP failed: %v", err)
	}

	if len(mock.Calls) != 1 {
		t.Fatalf("Expected 1 call, got %d", len(mock.Calls))
	}

	// Verify dhcp is in the command
	call := mock.Calls[0]
	found := false
	for _, arg := range call {
		if strings.Contains(strings.ToLower(arg), "dhcp") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Expected 'dhcp' in command args: %v", call)
	}
}

func TestRestoreDHCPError(t *testing.T) {
	mock := &MockCommandExecutor{
		ExecuteFunc: func(name string, args ...string) (string, error) {
			return "", errors.New("netsh failed")
		},
	}
	SetExecutor(mock)
	defer ResetExecutor()

	err := RestoreDHCP("Wi-Fi")
	if err == nil {
		t.Error("Expected error from RestoreDHCP")
	}
}

func TestRestoreDHCPValidation(t *testing.T) {
	mock := &MockCommandExecutor{}
	SetExecutor(mock)
	defer ResetExecutor()

	// Empty adapter should fail
	err := RestoreDHCP("")
	if err == nil {
		t.Error("Expected error for empty adapter")
	}
}

func TestRestoreStaticDNS(t *testing.T) {
	mock := &MockCommandExecutor{
		ExecuteFunc: func(name string, args ...string) (string, error) {
			return "OK!", nil
		},
	}
	SetExecutor(mock)
	defer ResetExecutor()

	err := RestoreStaticDNS("Wi-Fi", []string{"1.1.1.1", "1.0.0.1"})
	if err != nil {
		t.Errorf("RestoreStaticDNS failed: %v", err)
	}
}
