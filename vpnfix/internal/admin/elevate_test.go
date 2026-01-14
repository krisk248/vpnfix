package admin

import (
	"runtime"
	"testing"
)

func TestIsAdmin(t *testing.T) {
	// This test verifies the function returns a boolean without panicking
	result := IsAdmin()

	// On non-Windows platforms, it should always return false
	if runtime.GOOS != "windows" {
		if result != false {
			t.Errorf("Expected IsAdmin() to return false on %s, got true", runtime.GOOS)
		}
	}
	// On Windows, the result depends on actual privileges, so we just verify it runs
}

func TestCheckAdminAndWarn(t *testing.T) {
	// This test verifies the function executes without panicking
	// The actual warning output depends on admin status
	CheckAdminAndWarn()
}

func TestIsAdminReturnType(t *testing.T) {
	// Verify the function returns a bool
	var result bool = IsAdmin()
	_ = result // Use the variable to prevent compiler warning
}
