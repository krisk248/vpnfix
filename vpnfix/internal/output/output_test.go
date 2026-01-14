package output

import (
	"bytes"
	"strings"
	"testing"
)

func TestPrintSuccess(t *testing.T) {
	var buf bytes.Buffer
	SetWriter(&buf)
	defer ResetWriter()

	PrintSuccess("Operation completed")

	output := buf.String()
	if !strings.Contains(output, "[+]") {
		t.Errorf("Expected output to contain '[+]', got: %s", output)
	}
	if !strings.Contains(output, "Operation completed") {
		t.Errorf("Expected output to contain message, got: %s", output)
	}
}

func TestPrintWarning(t *testing.T) {
	var buf bytes.Buffer
	SetWriter(&buf)
	defer ResetWriter()

	PrintWarning("Warning message")

	output := buf.String()
	if !strings.Contains(output, "[!]") {
		t.Errorf("Expected output to contain '[!]', got: %s", output)
	}
	if !strings.Contains(output, "Warning message") {
		t.Errorf("Expected output to contain message, got: %s", output)
	}
}

func TestPrintError(t *testing.T) {
	var buf bytes.Buffer
	SetWriter(&buf)
	defer ResetWriter()

	PrintError("Error occurred")

	output := buf.String()
	if !strings.Contains(output, "[-]") {
		t.Errorf("Expected output to contain '[-]', got: %s", output)
	}
	if !strings.Contains(output, "Error occurred") {
		t.Errorf("Expected output to contain message, got: %s", output)
	}
}

func TestPrintInfo(t *testing.T) {
	var buf bytes.Buffer
	SetWriter(&buf)
	defer ResetWriter()

	PrintInfo("Info message")

	output := buf.String()
	if !strings.Contains(output, "[*]") {
		t.Errorf("Expected output to contain '[*]', got: %s", output)
	}
	if !strings.Contains(output, "Info message") {
		t.Errorf("Expected output to contain message, got: %s", output)
	}
}

func TestPrintSuccessf(t *testing.T) {
	var buf bytes.Buffer
	SetWriter(&buf)
	defer ResetWriter()

	PrintSuccessf("Added route: %s -> %s", "192.168.1.1", "10.0.0.1")

	output := buf.String()
	if !strings.Contains(output, "[+]") {
		t.Errorf("Expected output to contain '[+]', got: %s", output)
	}
	if !strings.Contains(output, "192.168.1.1") {
		t.Errorf("Expected output to contain IP, got: %s", output)
	}
	if !strings.Contains(output, "10.0.0.1") {
		t.Errorf("Expected output to contain gateway, got: %s", output)
	}
}

func TestPrintIndented(t *testing.T) {
	var buf bytes.Buffer
	SetWriter(&buf)
	defer ResetWriter()

	PrintIndented("Indented message")

	output := buf.String()
	if !strings.HasPrefix(output, "    ") {
		t.Errorf("Expected output to start with 4 spaces, got: %s", output)
	}
	if !strings.Contains(output, "Indented message") {
		t.Errorf("Expected output to contain message, got: %s", output)
	}
}

func TestPrintHeader(t *testing.T) {
	var buf bytes.Buffer
	SetWriter(&buf)
	defer ResetWriter()

	PrintHeader("vpnfix", "Starting profile...")

	output := buf.String()
	if !strings.Contains(output, "[vpnfix]") {
		t.Errorf("Expected output to contain header, got: %s", output)
	}
	if !strings.Contains(output, "Starting profile...") {
		t.Errorf("Expected output to contain message, got: %s", output)
	}
}
