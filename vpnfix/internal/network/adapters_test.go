package network

import (
	"errors"
	"testing"
)

func TestDisableAdapter(t *testing.T) {
	mock := &MockCommandExecutor{
		ExecuteFunc: func(name string, args ...string) (string, error) {
			return "OK!", nil
		},
	}
	SetExecutor(mock)
	defer ResetExecutor()

	err := DisableAdapter("VMware Network Adapter VMnet1")
	if err != nil {
		t.Errorf("DisableAdapter failed: %v", err)
	}

	if len(mock.Calls) != 1 {
		t.Fatalf("Expected 1 call, got %d", len(mock.Calls))
	}

	call := mock.Calls[0]
	if call[0] != "netsh" {
		t.Errorf("Expected 'netsh' command, got '%s'", call[0])
	}
}

func TestDisableAdapterError(t *testing.T) {
	mock := &MockCommandExecutor{
		ExecuteFunc: func(name string, args ...string) (string, error) {
			return "", errors.New("netsh failed")
		},
	}
	SetExecutor(mock)
	defer ResetExecutor()

	err := DisableAdapter("VMware Network Adapter VMnet1")
	if err == nil {
		t.Error("Expected error from DisableAdapter")
	}
}

func TestDisableAdapterValidation(t *testing.T) {
	mock := &MockCommandExecutor{}
	SetExecutor(mock)
	defer ResetExecutor()

	// Empty adapter name should fail
	err := DisableAdapter("")
	if err == nil {
		t.Error("Expected error for empty adapter name")
	}
}

func TestEnableAdapter(t *testing.T) {
	mock := &MockCommandExecutor{
		ExecuteFunc: func(name string, args ...string) (string, error) {
			return "OK!", nil
		},
	}
	SetExecutor(mock)
	defer ResetExecutor()

	err := EnableAdapter("VMware Network Adapter VMnet1")
	if err != nil {
		t.Errorf("EnableAdapter failed: %v", err)
	}

	if len(mock.Calls) != 1 {
		t.Fatalf("Expected 1 call, got %d", len(mock.Calls))
	}

	call := mock.Calls[0]
	if call[0] != "netsh" {
		t.Errorf("Expected 'netsh' command, got '%s'", call[0])
	}
}

func TestEnableAdapterError(t *testing.T) {
	mock := &MockCommandExecutor{
		ExecuteFunc: func(name string, args ...string) (string, error) {
			return "", errors.New("netsh failed")
		},
	}
	SetExecutor(mock)
	defer ResetExecutor()

	err := EnableAdapter("VMware Network Adapter VMnet1")
	if err == nil {
		t.Error("Expected error from EnableAdapter")
	}
}

func TestEnableAdapterValidation(t *testing.T) {
	mock := &MockCommandExecutor{}
	SetExecutor(mock)
	defer ResetExecutor()

	// Empty adapter name should fail
	err := EnableAdapter("")
	if err == nil {
		t.Error("Expected error for empty adapter name")
	}
}

func TestAdapterExists(t *testing.T) {
	mock := &MockCommandExecutor{
		ExecuteFunc: func(name string, args ...string) (string, error) {
			return `
Admin State    State          Type             Interface Name
-------------------------------------------------------------------------
Enabled        Connected      Dedicated        Wi-Fi
Enabled        Disconnected   Dedicated        Ethernet
Enabled        Disconnected   Dedicated        VMware Network Adapter VMnet1
`, nil
		},
	}
	SetExecutor(mock)
	defer ResetExecutor()

	exists := AdapterExists("Wi-Fi")
	if !exists {
		t.Error("Expected Wi-Fi adapter to exist")
	}

	exists = AdapterExists("VMware Network Adapter VMnet1")
	if !exists {
		t.Error("Expected VMware adapter to exist")
	}

	exists = AdapterExists("NonExistent")
	if exists {
		t.Error("Expected NonExistent adapter to not exist")
	}
}

func TestAdapterExistsError(t *testing.T) {
	mock := &MockCommandExecutor{
		ExecuteFunc: func(name string, args ...string) (string, error) {
			return "", errors.New("netsh failed")
		},
	}
	SetExecutor(mock)
	defer ResetExecutor()

	// Should return false on error
	exists := AdapterExists("Wi-Fi")
	if exists {
		t.Error("Expected false on error")
	}
}
