package main

import (
	"bytes"
	"strings"
	"testing"
)

const (
	cliVector1Hex      = "ff00000000000000000000000000000000000000000000000000000000000000"
	cliVector1BE       = "115339776388732929035197660848497720713218148788040405586178452820382218977280"
	cliVector1LE       = "255"
	cliVector3HexLower = "ffffffff"
	cliVector3Decimal  = "4294967295"
)

func TestCLIHexToLittleEndian(t *testing.T) {
	var out bytes.Buffer
	t.Log("Running CLI command hex-to-le for vector 1")
	if err := run([]string{"hex-to-le", "-hex", cliVector1Hex, "-bytes", "32"}, &out); err != nil {
		t.Fatalf("run() error: %v", err)
	}

	got := strings.TrimSpace(out.String())
	if got != cliVector1LE {
		t.Fatalf("hex-to-le output = %s, want %s", got, cliVector1LE)
	}
}

func TestCLIHexToBigEndian(t *testing.T) {
	var out bytes.Buffer
	t.Log("Running CLI command hex-to-be for vector 1")
	if err := run([]string{"hex-to-be", "-hex", cliVector1Hex, "-bytes", "32"}, &out); err != nil {
		t.Fatalf("run() error: %v", err)
	}

	got := strings.TrimSpace(out.String())
	if got != cliVector1BE {
		t.Fatalf("hex-to-be output = %s, want %s", got, cliVector1BE)
	}
}

func TestCLILittleEndianToHex(t *testing.T) {
	var out bytes.Buffer
	t.Log("Running CLI command le-to-hex for vector 3")
	if err := run([]string{"le-to-hex", "-value", cliVector3Decimal, "-bytes", "4"}, &out); err != nil {
		t.Fatalf("run() error: %v", err)
	}

	got := strings.TrimSpace(out.String())
	if got != cliVector3HexLower {
		t.Fatalf("le-to-hex output = %s, want %s", got, cliVector3HexLower)
	}
}

func TestCLIBigEndianToHex(t *testing.T) {
	var out bytes.Buffer
	t.Log("Running CLI command be-to-hex for vector 3")
	if err := run([]string{"be-to-hex", "-value", cliVector3Decimal, "-bytes", "4"}, &out); err != nil {
		t.Fatalf("run() error: %v", err)
	}

	got := strings.TrimSpace(out.String())
	if got != cliVector3HexLower {
		t.Fatalf("be-to-hex output = %s, want %s", got, cliVector3HexLower)
	}
}

func TestCLIRejectsInvalidInput(t *testing.T) {
	var out bytes.Buffer
	t.Log("Running CLI command with invalid hex input")
	if err := run([]string{"hex-to-be", "-hex", "zzzz", "-bytes", "2"}, &out); err == nil {
		t.Fatalf("expected CLI error for invalid hex")
	}
}
