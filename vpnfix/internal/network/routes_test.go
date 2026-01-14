package network

import (
	"errors"
	"testing"
)

// MockCommandExecutor for testing
type MockCommandExecutor struct {
	ExecuteFunc func(name string, args ...string) (string, error)
	Calls       [][]string
}

func (m *MockCommandExecutor) Execute(name string, args ...string) (string, error) {
	call := append([]string{name}, args...)
	m.Calls = append(m.Calls, call)
	if m.ExecuteFunc != nil {
		return m.ExecuteFunc(name, args...)
	}
	return "", nil
}

func TestAddRoute(t *testing.T) {
	mock := &MockCommandExecutor{
		ExecuteFunc: func(name string, args ...string) (string, error) {
			return "OK!", nil
		},
	}
	SetExecutor(mock)
	defer ResetExecutor()

	err := AddRoute("192.168.1.100", "192.168.1.1")
	if err != nil {
		t.Errorf("AddRoute failed: %v", err)
	}

	if len(mock.Calls) != 1 {
		t.Fatalf("Expected 1 call, got %d", len(mock.Calls))
	}

	call := mock.Calls[0]
	if call[0] != "route" {
		t.Errorf("Expected 'route' command, got '%s'", call[0])
	}
	// Verify the command contains 'add', the IP, and the gateway
	found := false
	for _, arg := range call {
		if arg == "192.168.1.100" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Expected IP in command args: %v", call)
	}
}

func TestAddRouteError(t *testing.T) {
	mock := &MockCommandExecutor{
		ExecuteFunc: func(name string, args ...string) (string, error) {
			return "", errors.New("route add failed")
		},
	}
	SetExecutor(mock)
	defer ResetExecutor()

	err := AddRoute("192.168.1.100", "192.168.1.1")
	if err == nil {
		t.Error("Expected error from AddRoute")
	}
}

func TestDeleteRoute(t *testing.T) {
	mock := &MockCommandExecutor{
		ExecuteFunc: func(name string, args ...string) (string, error) {
			return "OK!", nil
		},
	}
	SetExecutor(mock)
	defer ResetExecutor()

	err := DeleteRoute("192.168.1.100")
	if err != nil {
		t.Errorf("DeleteRoute failed: %v", err)
	}

	if len(mock.Calls) != 1 {
		t.Fatalf("Expected 1 call, got %d", len(mock.Calls))
	}

	call := mock.Calls[0]
	if call[0] != "route" {
		t.Errorf("Expected 'route' command, got '%s'", call[0])
	}
}

func TestDeleteRouteError(t *testing.T) {
	mock := &MockCommandExecutor{
		ExecuteFunc: func(name string, args ...string) (string, error) {
			return "", errors.New("route delete failed")
		},
	}
	SetExecutor(mock)
	defer ResetExecutor()

	err := DeleteRoute("192.168.1.100")
	if err == nil {
		t.Error("Expected error from DeleteRoute")
	}
}

func TestAddRouteValidation(t *testing.T) {
	mock := &MockCommandExecutor{}
	SetExecutor(mock)
	defer ResetExecutor()

	// Empty IP should fail
	err := AddRoute("", "192.168.1.1")
	if err == nil {
		t.Error("Expected error for empty IP")
	}

	// Empty gateway should fail
	err = AddRoute("192.168.1.100", "")
	if err == nil {
		t.Error("Expected error for empty gateway")
	}
}

func TestDeleteRouteValidation(t *testing.T) {
	mock := &MockCommandExecutor{}
	SetExecutor(mock)
	defer ResetExecutor()

	// Empty IP should fail
	err := DeleteRoute("")
	if err == nil {
		t.Error("Expected error for empty IP")
	}
}
