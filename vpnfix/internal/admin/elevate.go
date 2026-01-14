package admin

import (
	"vpnfix/internal/output"
)

// CheckAdminAndWarn checks for admin privileges and prints a warning if not elevated
func CheckAdminAndWarn() {
	if !IsAdmin() {
		output.PrintWarning("Not running as administrator. Network changes may fail.")
	}
}
