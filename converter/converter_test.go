package converter

import (
	"math/big"
	"strings"
	"testing"

	"github.com/pkg/errors"
)

const (
	vector1Hex          = "ff00000000000000000000000000000000000000000000000000000000000000"
	vector1Bytes        = 32
	vector1LittleEndian = "255"
	vector1BigEndian    = "115339776388732929035197660848497720713218148788040405586178452820382218977280"

	vector2Hex          = "aaaa000000000000000000000000000000000000000000000000000000000000"
	vector2Bytes        = 32
	vector2LittleEndian = "43690"
	vector2BigEndian    = "77193548260167611359494267807458109956502771454495792280332974934474558013440"

	vector3Hex          = "FFFFFFFF"
	vector3Bytes        = 4
	vector3LittleEndian = "4294967295"
	vector3BigEndian    = "4294967295"

	vector4Bytes         = 512
	vector4LittleEndian  = "240"
	vector4FirstNibble   = "F"
	vector4ZeroHexDigits = 1023
	vector4NibbleBits    = 4
)

func TestHexToLittleEndianDecimalMatchesMethodicalVectors(t *testing.T) {
	t.Log("Verifying vector 1 little-endian conversion")
	assertHexToLittleEndian(t, vector1Hex, vector1Bytes, vector1LittleEndian)

	t.Log("Verifying vector 2 little-endian conversion")
	assertHexToLittleEndian(t, vector2Hex, vector2Bytes, vector2LittleEndian)

	t.Log("Verifying vector 3 little-endian conversion")
	assertHexToLittleEndian(t, vector3Hex, vector3Bytes, vector3LittleEndian)

	t.Log("Verifying vector 4 little-endian conversion")
	vector4Hex := buildVector4Hex()
	assertHexToLittleEndian(t, vector4Hex, vector4Bytes, vector4LittleEndian)
}

func TestHexToBigEndianDecimalMatchesMethodicalVectors(t *testing.T) {
	t.Log("Verifying vector 1 big-endian conversion")
	assertHexToBigEndian(t, vector1Hex, vector1Bytes, vector1BigEndian)

	t.Log("Verifying vector 2 big-endian conversion")
	assertHexToBigEndian(t, vector2Hex, vector2Bytes, vector2BigEndian)

	t.Log("Verifying vector 3 big-endian conversion")
	assertHexToBigEndian(t, vector3Hex, vector3Bytes, vector3BigEndian)

	t.Log("Verifying vector 4 big-endian conversion")
	vector4Hex := buildVector4Hex()
	assertHexToBigEndian(t, vector4Hex, vector4Bytes, buildVector4BigEndian())
}

func TestDecimalToHexRoundTrip(t *testing.T) {
	testCases := []struct {
		name          string
		hexValue      string
		numberOfBytes int
		decimalValue  string
	}{
		{
			name:          "vector1",
			hexValue:      vector1Hex,
			numberOfBytes: vector1Bytes,
			decimalValue:  vector1BigEndian,
		},
		{
			name:          "vector2",
			hexValue:      vector2Hex,
			numberOfBytes: vector2Bytes,
			decimalValue:  vector2BigEndian,
		},
		{
			name:          "vector3",
			hexValue:      strings.ToLower(vector3Hex),
			numberOfBytes: vector3Bytes,
			decimalValue:  vector3BigEndian,
		},
		{
			name:          "vector4",
			hexValue:      buildVector4Hex(),
			numberOfBytes: vector4Bytes,
			decimalValue:  buildVector4BigEndian(),
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name+"-big-endian", func(t *testing.T) {
			encodedHex, err := BigEndianDecimalToHex(testCase.decimalValue, testCase.numberOfBytes)
			if err != nil {
				t.Fatalf("BigEndianDecimalToHex() error: %v", err)
			}
			if encodedHex != strings.ToLower(testCase.hexValue) {
				t.Fatalf("BigEndianDecimalToHex() = %s, want %s", encodedHex, strings.ToLower(testCase.hexValue))
			}
		})

		t.Run(testCase.name+"-little-endian", func(t *testing.T) {
			littleEndianDecimal, err := HexToLittleEndianDecimal(testCase.hexValue, testCase.numberOfBytes)
			if err != nil {
				t.Fatalf("HexToLittleEndianDecimal() error: %v", err)
			}

			encodedHex, err := LittleEndianDecimalToHex(littleEndianDecimal, testCase.numberOfBytes)
			if err != nil {
				t.Fatalf("LittleEndianDecimalToHex() error: %v", err)
			}
			if encodedHex != strings.ToLower(testCase.hexValue) {
				t.Fatalf("LittleEndianDecimalToHex() = %s, want %s", encodedHex, strings.ToLower(testCase.hexValue))
			}
		})
	}
}

func TestSupportsUpperAndLowerCaseHex(t *testing.T) {
	t.Log("Checking lower-case input")
	lowerCaseValue, err := HexToBigEndianDecimal(strings.ToLower(vector3Hex), vector3Bytes)
	if err != nil {
		t.Fatalf("HexToBigEndianDecimal() lower-case error: %v", err)
	}

	t.Log("Checking upper-case input")
	upperCaseValue, err := HexToBigEndianDecimal(strings.ToUpper(vector3Hex), vector3Bytes)
	if err != nil {
		t.Fatalf("HexToBigEndianDecimal() upper-case error: %v", err)
	}

	if lowerCaseValue != upperCaseValue {
		t.Fatalf("case-sensitive result mismatch: lower=%s upper=%s", lowerCaseValue, upperCaseValue)
	}
}

func TestPreservesLeadingZerosOnReverseConversion(t *testing.T) {
	t.Log("Converting decimal 1 into a 4-byte big-endian hex value")
	hexValue, err := BigEndianDecimalToHex("1", 4)
	if err != nil {
		t.Fatalf("BigEndianDecimalToHex() error: %v", err)
	}

	if hexValue != "00000001" {
		t.Fatalf("BigEndianDecimalToHex() = %s, want 00000001", hexValue)
	}
}

func TestRejectsOddLengthHex(t *testing.T) {
	_, err := HexToBigEndianDecimal("abc", 2)
	if !errors.Is(err, ErrInvalidHex) {
		t.Fatalf("HexToBigEndianDecimal() error = %v, want ErrInvalidHex", err)
	}
}

func TestRejectsLengthMismatch(t *testing.T) {
	_, err := HexToBigEndianDecimal("abcd", 3)
	if !errors.Is(err, ErrLengthMismatch) {
		t.Fatalf("HexToBigEndianDecimal() error = %v, want ErrLengthMismatch", err)
	}
}

func TestRejectsNonHexSymbols(t *testing.T) {
	_, err := HexToBigEndianDecimal("zzzz", 2)
	if !errors.Is(err, ErrInvalidHex) {
		t.Fatalf("HexToBigEndianDecimal() error = %v, want ErrInvalidHex", err)
	}
}

func TestRejectsNegativeDecimalInput(t *testing.T) {
	_, err := BigEndianDecimalToHex("-1", 4)
	if !errors.Is(err, ErrInvalidDecimal) {
		t.Fatalf("BigEndianDecimalToHex() error = %v, want ErrInvalidDecimal", err)
	}
}

func TestRejectsOverflowForDeclaredByteCount(t *testing.T) {
	_, err := BigEndianDecimalToHex("256", 1)
	if !errors.Is(err, ErrValueOverflow) {
		t.Fatalf("BigEndianDecimalToHex() error = %v, want ErrValueOverflow", err)
	}
}

func assertHexToLittleEndian(t *testing.T, hexValue string, numberOfBytes int, expectedDecimal string) {
	t.Helper()

	convertedValue, err := HexToLittleEndianDecimal(hexValue, numberOfBytes)
	if err != nil {
		t.Fatalf("HexToLittleEndianDecimal() error: %v", err)
	}
	if convertedValue != expectedDecimal {
		t.Fatalf("HexToLittleEndianDecimal() = %s, want %s", convertedValue, expectedDecimal)
	}
}

func assertHexToBigEndian(t *testing.T, hexValue string, numberOfBytes int, expectedDecimal string) {
	t.Helper()

	convertedValue, err := HexToBigEndianDecimal(hexValue, numberOfBytes)
	if err != nil {
		t.Fatalf("HexToBigEndianDecimal() error: %v", err)
	}
	if convertedValue != expectedDecimal {
		t.Fatalf("HexToBigEndianDecimal() = %s, want %s", convertedValue, expectedDecimal)
	}
}

func buildVector4Hex() string {
	return strings.ToLower(vector4FirstNibble + strings.Repeat("0", vector4ZeroHexDigits))
}

func buildVector4BigEndian() string {
	vectorValue := big.NewInt(15)
	vectorValue.Lsh(vectorValue, vector4ZeroHexDigits*vector4NibbleBits)
	return vectorValue.String()
}
