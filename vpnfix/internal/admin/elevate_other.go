//go:build !windows

package admin

// IsAdmin returns false on non-Windows platforms
// This tool is designed for Windows only
func IsAdmin() bool {
	return false
}
