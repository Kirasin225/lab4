package converter

import (
	"encoding/hex"
	"math/big"
	"strings"

	"github.com/pkg/errors"
)

// HexToLittleEndianDecimal converts a fixed-width hex string into an unsigned decimal string using little-endian byte order.
func HexToLittleEndianDecimal(hexValue string, numberOfBytes int) (string, error) {
	decodedBytes, err := decodeFixedWidthHex(hexValue, numberOfBytes)
	if err != nil {
		return "", errors.Wrap(err, "decode little-endian hex")
	}

	reversedBytes := reverseBytes(decodedBytes)
	return new(big.Int).SetBytes(reversedBytes).String(), nil
}

// HexToBigEndianDecimal converts a fixed-width hex string into an unsigned decimal string using big-endian byte order.
func HexToBigEndianDecimal(hexValue string, numberOfBytes int) (string, error) {
	decodedBytes, err := decodeFixedWidthHex(hexValue, numberOfBytes)
	if err != nil {
		return "", errors.Wrap(err, "decode big-endian hex")
	}

	return new(big.Int).SetBytes(decodedBytes).String(), nil
}

// LittleEndianDecimalToHex converts an unsigned decimal string into a fixed-width hex string using little-endian byte order.
func LittleEndianDecimalToHex(decimalValue string, numberOfBytes int) (string, error) {
	decodedValue, err := parseUnsignedDecimal(decimalValue)
	if err != nil {
		return "", errors.Wrap(err, "parse little-endian decimal")
	}

	fixedWidthBytes, err := encodeBigEndianFixedWidth(decodedValue, numberOfBytes)
	if err != nil {
		return "", errors.Wrap(err, "encode little-endian decimal")
	}

	return hex.EncodeToString(reverseBytes(fixedWidthBytes)), nil
}

// BigEndianDecimalToHex converts an unsigned decimal string into a fixed-width hex string using big-endian byte order.
func BigEndianDecimalToHex(decimalValue string, numberOfBytes int) (string, error) {
	decodedValue, err := parseUnsignedDecimal(decimalValue)
	if err != nil {
		return "", errors.Wrap(err, "parse big-endian decimal")
	}

	fixedWidthBytes, err := encodeBigEndianFixedWidth(decodedValue, numberOfBytes)
	if err != nil {
		return "", errors.Wrap(err, "encode big-endian decimal")
	}

	return hex.EncodeToString(fixedWidthBytes), nil
}

func decodeFixedWidthHex(hexValue string, numberOfBytes int) ([]byte, error) {
	if numberOfBytes <= 0 {
		return nil, errors.Wrapf(ErrInvalidByteCount, "byte count must be > 0: %d", numberOfBytes)
	}

	normalizedHex := strings.TrimSpace(hexValue)
	if normalizedHex == "" {
		return nil, errors.Wrap(ErrInvalidHex, "hex value is empty")
	}
	if len(normalizedHex)%hexDigitsPerByte != 0 {
		return nil, errors.Wrap(ErrInvalidHex, "hex value length must be even")
	}

	expectedLength := numberOfBytes * hexDigitsPerByte
	if len(normalizedHex) != expectedLength {
		return nil, errors.Wrapf(ErrLengthMismatch, "got %d hex digits want %d", len(normalizedHex), expectedLength)
	}

	decodedBytes, err := hex.DecodeString(normalizedHex)
	if err != nil {
		return nil, errors.Wrap(ErrInvalidHex, err.Error())
	}

	return decodedBytes, nil
}

func parseUnsignedDecimal(decimalValue string) (*big.Int, error) {
	normalizedDecimal := strings.TrimSpace(decimalValue)
	if normalizedDecimal == "" {
		return nil, errors.Wrap(ErrInvalidDecimal, "decimal value is empty")
	}

	parsedValue, ok := new(big.Int).SetString(normalizedDecimal, decimalBase)
	if !ok {
		return nil, errors.Wrapf(ErrInvalidDecimal, "cannot parse decimal value: %s", normalizedDecimal)
	}
	if parsedValue.Sign() < 0 {
		return nil, errors.Wrapf(ErrInvalidDecimal, "negative decimal value: %s", normalizedDecimal)
	}

	return parsedValue, nil
}

func encodeBigEndianFixedWidth(value *big.Int, numberOfBytes int) ([]byte, error) {
	if numberOfBytes <= 0 {
		return nil, errors.Wrapf(ErrInvalidByteCount, "byte count must be > 0: %d", numberOfBytes)
	}
	if value == nil {
		return nil, errors.Wrap(ErrInvalidDecimal, "nil decimal value")
	}
	if value.Sign() < 0 {
		return nil, errors.Wrap(ErrInvalidDecimal, "negative decimal value")
	}

	rawBytes := value.Bytes()
	if len(rawBytes) > numberOfBytes {
		return nil, errors.Wrapf(ErrValueOverflow, "value uses %d bytes but only %d allowed", len(rawBytes), numberOfBytes)
	}

	fixedWidthBytes := make([]byte, numberOfBytes)
	copy(fixedWidthBytes[numberOfBytes-len(rawBytes):], rawBytes)
	return fixedWidthBytes, nil
}

func reverseBytes(input []byte) []byte {
	reversed := make([]byte, len(input))
	copy(reversed, input)

	left := 0
	right := len(reversed) - 1
	for left < right {
		reversed[left], reversed[right] = reversed[right], reversed[left]
		left++
		right--
	}

	return reversed
}
