# Lab 4: HEX and Unsigned Integer Conversion with Endianness

This project implements a small Go library and CLI for converting fixed-width hexadecimal values into unsigned decimal integers and back, while respecting byte order. The implementation supports both `little-endian` and `big-endian` representations and uses `math/big.Int` so it can safely handle values much larger than native integer types.

## Goal

The goal of the lab is to understand how multi-byte values are stored in memory and how the same byte sequence is interpreted differently depending on byte order.

## Endianness

- `big-endian` treats the first byte as the most significant byte;
- `little-endian` treats the first byte as the least significant byte.

For example, the same byte sequence can represent different unsigned integers depending on the selected byte order.

## Public API

The `converter` package exports four functions:

- `HexToLittleEndianDecimal(hexValue string, numberOfBytes int) (string, error)`
- `HexToBigEndianDecimal(hexValue string, numberOfBytes int) (string, error)`
- `LittleEndianDecimalToHex(decimalValue string, numberOfBytes int) (string, error)`
- `BigEndianDecimalToHex(decimalValue string, numberOfBytes int) (string, error)`

Rules:
- the input `HEX` value is accepted without `0x`;
- upper-case and lower-case hex are both supported;
- the hex length must be exactly `numberOfBytes * 2`;
- the reverse conversion always returns lower-case hex padded with leading zeros to the exact width;
- decimal values are parsed as unsigned integers of arbitrary size through `math/big.Int`.

## CLI

```bash
go run . hex-to-le -hex <value> -bytes <n>
go run . hex-to-be -hex <value> -bytes <n>
go run . le-to-hex -value <decimal> -bytes <n>
go run . be-to-hex -value <decimal> -bytes <n>
```

### Examples

```bash
go run . hex-to-le -hex ff00000000000000000000000000000000000000000000000000000000000000 -bytes 32
go run . hex-to-be -hex ff00000000000000000000000000000000000000000000000000000000000000 -bytes 32
go run . le-to-hex -value 4294967295 -bytes 4
go run . be-to-hex -value 4294967295 -bytes 4
```

## Test Vectors

| Vector | HEX value | Bytes | Little-endian decimal | Big-endian decimal |
| --- | --- | ---: | ---: | --- |
| 1 | `ff00000000000000000000000000000000000000000000000000000000000000` | 32 | `255` | `115339776388732929035197660848497720713218148788040405586178452820382218977280` |
| 2 | `aaaa000000000000000000000000000000000000000000000000000000000000` | 32 | `43690` | `77193548260167611359494267807458109956502771454495792280332974934474558013440` |
| 3 | `FFFFFFFF` | 4 | `4294967295` | `4294967295` |
| 4 | `f` followed by `1023` zero hex digits (`512` bytes total) | 512 | `240` | exact decimal value is verified in automated tests and matches the methodical instructions |

## Validation

```bash
go test ./...
go vet ./...
```

## Submission Result

The required submission result is a public GitHub link with the implementation.
