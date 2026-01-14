package output

import (
	"fmt"
	"io"
	"os"

	"github.com/fatih/color"
)

var (
	writer io.Writer = os.Stdout

	greenBold  = color.New(color.FgGreen, color.Bold)
	yellowBold = color.New(color.FgYellow, color.Bold)
	redBold    = color.New(color.FgRed, color.Bold)
	cyanBold   = color.New(color.FgCyan, color.Bold)
	whiteBold  = color.New(color.FgWhite, color.Bold)
)

// SetWriter sets the output writer for testing purposes
func SetWriter(w io.Writer) {
	writer = w
	// Disable colors when redirecting output for testability
	color.NoColor = true
}

// ResetWriter resets the output writer to stdout
func ResetWriter() {
	writer = os.Stdout
	color.NoColor = false
}

// PrintSuccess prints a success message with green [+] prefix
func PrintSuccess(message string) {
	fmt.Fprintf(writer, "[+] %s\n", message)
}

// PrintSuccessf prints a formatted success message with green [+] prefix
func PrintSuccessf(format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	PrintSuccess(message)
}

// PrintWarning prints a warning message with yellow [!] prefix
func PrintWarning(message string) {
	fmt.Fprintf(writer, "[!] %s\n", message)
}

// PrintWarningf prints a formatted warning message with yellow [!] prefix
func PrintWarningf(format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	PrintWarning(message)
}

// PrintError prints an error message with red [-] prefix
func PrintError(message string) {
	fmt.Fprintf(writer, "[-] %s\n", message)
}

// PrintErrorf prints a formatted error message with red [-] prefix
func PrintErrorf(format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	PrintError(message)
}

// PrintInfo prints an info message with cyan [*] prefix
func PrintInfo(message string) {
	fmt.Fprintf(writer, "[*] %s\n", message)
}

// PrintInfof prints a formatted info message with cyan [*] prefix
func PrintInfof(format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	PrintInfo(message)
}

// PrintIndented prints a message with 4-space indentation
func PrintIndented(message string) {
	fmt.Fprintf(writer, "    %s\n", message)
}

// PrintIndentedf prints a formatted message with 4-space indentation
func PrintIndentedf(format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	PrintIndented(message)
}

// PrintHeader prints a header message with application name
func PrintHeader(appName, message string) {
	fmt.Fprintf(writer, "[%s] %s\n", appName, message)
}

// PrintHeaderf prints a formatted header message with application name
func PrintHeaderf(appName, format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	PrintHeader(appName, message)
}

// PrintBlank prints an empty line
func PrintBlank() {
	fmt.Fprintln(writer)
}

// Print prints a message without any prefix
func Print(message string) {
	fmt.Fprintf(writer, "%s\n", message)
}

// Printf prints a formatted message without any prefix
func Printf(format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	Print(message)
}

// PrintColored functions for actual terminal output with colors

// PrintSuccessColored prints success with green color to actual terminal
func PrintSuccessColored(message string) {
	greenBold.Print("[+] ")
	fmt.Println(message)
}

// PrintWarningColored prints warning with yellow color to actual terminal
func PrintWarningColored(message string) {
	yellowBold.Print("[!] ")
	fmt.Println(message)
}

// PrintErrorColored prints error with red color to actual terminal
func PrintErrorColored(message string) {
	redBold.Print("[-] ")
	fmt.Println(message)
}

// PrintInfoColored prints info with cyan color to actual terminal
func PrintInfoColored(message string) {
	cyanBold.Print("[*] ")
	fmt.Println(message)
}

// PrintHeaderColored prints header with white bold color to actual terminal
func PrintHeaderColored(appName, message string) {
	whiteBold.Printf("[%s] ", appName)
	fmt.Println(message)
}
