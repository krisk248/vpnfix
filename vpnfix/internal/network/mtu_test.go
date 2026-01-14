package network

import (
	"errors"
	"testing"
)

func TestSetMTU(t *testing.T) {
	mock := &MockCommandExecutor{
		ExecuteFunc: func(name string, args ...string) (string, error) {
			return "OK!", nil
		},
	}
	SetExecutor(mock)
	defer ResetExecutor()

	err := SetMTU("Wi-Fi", 1400)
	if err != nil {
		t.Errorf("SetMTU failed: %v", err)
	}

	if len(mock.Calls) != 1 {
		t.Fatalf("Expected 1 call, got %d", len(mock.Calls))
	}

	call := mock.Calls[0]
	if call[0] != "netsh" {
		t.Errorf("Expected 'netsh' command, got '%s'", call[0])
	}
}

func TestSetMTUError(t *testing.T) {
	mock := &MockCommandExecutor{
		ExecuteFunc: func(name string, args ...string) (string, error) {
			return "", errors.New("netsh failed")
		},
	}
	SetExecutor(mock)
	defer ResetExecutor()

	err := SetMTU("Wi-Fi", 1400)
	if err == nil {
		t.Error("Expected error from SetMTU")
	}
}

func TestSetMTUValidation(t *testing.T) {
	mock := &MockCommandExecutor{}
	SetExecutor(mock)
	defer ResetExecutor()

	// Empty adapter should fail
	err := SetMTU("", 1400)
	if err == nil {
		t.Error("Expected error for empty adapter")
	}

	// MTU too low should fail
	err = SetMTU("Wi-Fi", 0)
	if err == nil {
		t.Error("Expected error for zero MTU")
	}

	// MTU too high should fail
	err = SetMTU("Wi-Fi", 10000)
	if err == nil {
		t.Error("Expected error for MTU > 9000")
	}
}

func TestRestoreMTU(t *testing.T) {
	mock := &MockCommandExecutor{
		ExecuteFunc: func(name string, args ...string) (string, error) {
			return "OK!", nil
		},
	}
	SetExecutor(mock)
	defer ResetExecutor()

	err := RestoreMTU("Wi-Fi", 1500)
	if err != nil {
		t.Errorf("RestoreMTU failed: %v", err)
	}

	if len(mock.Calls) != 1 {
		t.Fatalf("Expected 1 call, got %d", len(mock.Calls))
	}
}

func TestRestoreMTUError(t *testing.T) {
	mock := &MockCommandExecutor{
		ExecuteFunc: func(name string, args ...string) (string, error) {
			return "", errors.New("netsh failed")
		},
	}
	SetExecutor(mock)
	defer ResetExecutor()

	err := RestoreMTU("Wi-Fi", 1500)
	if err == nil {
		t.Error("Expected error from RestoreMTU")
	}
}

func TestGetMTU(t *testing.T) {
	mock := &MockCommandExecutor{
		ExecuteFunc: func(name string, args ...string) (string, error) {
			// Simulate netsh output
			return "   MTU  MediaSenseState   Bytes In  Bytes Out  Interface\n------  ---------------  ---------  ---------  -------------\n  1500                1  123456789   12345678  Wi-Fi", nil
		},
	}
	SetExecutor(mock)
	defer ResetExecutor()

	mtu, err := GetMTU("Wi-Fi")
	if err != nil {
		t.Errorf("GetMTU failed: %v", err)
	}
	if mtu != 1500 {
		t.Errorf("Expected MTU=1500, got %d", mtu)
	}
}

func TestGetMTUNotFound(t *testing.T) {
	mock := &MockCommandExecutor{
		ExecuteFunc: func(name string, args ...string) (string, error) {
			return "No matching entries found.", nil
		},
	}
	SetExecutor(mock)
	defer ResetExecutor()

	_, err := GetMTU("NonExistent")
	if err == nil {
		t.Error("Expected error for non-existent adapter")
	}
}
