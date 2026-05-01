package converter

import stderrs "errors"

var (
	// ErrInvalidByteCount indicates that the byte width is not a positive integer.
	ErrInvalidByteCount = stderrs.New("invalid byte count")
	// ErrInvalidHex indicates that the input value is not a valid hexadecimal string.
	ErrInvalidHex = stderrs.New("invalid hex value")
	// ErrInvalidDecimal indicates that the input value is not a valid unsigned decimal integer.
	ErrInvalidDecimal = stderrs.New("invalid decimal value")
	// ErrLengthMismatch indicates that the hex value length does not match the declared byte width.
	ErrLengthMismatch = stderrs.New("hex length does not match byte count")
	// ErrValueOverflow indicates that a decimal value does not fit into the requested number of bytes.
	ErrValueOverflow = stderrs.New("value does not fit into byte count")
)
