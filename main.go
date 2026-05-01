package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/pkg/errors"

	"lab4_hex_endian_converter/converter"
)

func main() {
	log.SetFlags(log.LstdFlags | log.LUTC)

	if err := run(os.Args[1:], os.Stdout); err != nil {
		log.Printf("%+v", err)
		os.Exit(exitCodeError)
	}

	os.Exit(exitCodeSuccess)
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		printUsage(out)
		return errors.Errorf("missing command")
	}

	switch args[0] {
	case "hex-to-le":
		return runHexToLittleEndian(args[1:], out)
	case "hex-to-be":
		return runHexToBigEndian(args[1:], out)
	case "le-to-hex":
		return runLittleEndianToHex(args[1:], out)
	case "be-to-hex":
		return runBigEndianToHex(args[1:], out)
	case "-h", "--help", "help":
		printUsage(out)
		return nil
	default:
		printUsage(out)
		return errors.Errorf("unknown command: %s", args[0])
	}
}

func printUsage(out io.Writer) {
	_, _ = fmt.Fprintln(out, "Usage:")
	_, _ = fmt.Fprintln(out, "  go run . hex-to-le -hex <value> -bytes <n>")
	_, _ = fmt.Fprintln(out, "  go run . hex-to-be -hex <value> -bytes <n>")
	_, _ = fmt.Fprintln(out, "  go run . le-to-hex -value <decimal> -bytes <n>")
	_, _ = fmt.Fprintln(out, "  go run . be-to-hex -value <decimal> -bytes <n>")
}

func runHexToLittleEndian(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("hex-to-le", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	hexValue := fs.String("hex", "", "hexadecimal input value")
	numberOfBytes := fs.Int("bytes", 0, "declared number of bytes")
	if err := fs.Parse(args); err != nil {
		return errors.Wrap(err, "parse flags")
	}

	convertedValue, err := converter.HexToLittleEndianDecimal(*hexValue, *numberOfBytes)
	if err != nil {
		return errors.Wrap(err, "convert hex to little-endian decimal")
	}

	_, err = fmt.Fprintln(out, convertedValue)
	return errors.Wrap(err, "write output")
}

func runHexToBigEndian(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("hex-to-be", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	hexValue := fs.String("hex", "", "hexadecimal input value")
	numberOfBytes := fs.Int("bytes", 0, "declared number of bytes")
	if err := fs.Parse(args); err != nil {
		return errors.Wrap(err, "parse flags")
	}

	convertedValue, err := converter.HexToBigEndianDecimal(*hexValue, *numberOfBytes)
	if err != nil {
		return errors.Wrap(err, "convert hex to big-endian decimal")
	}

	_, err = fmt.Fprintln(out, convertedValue)
	return errors.Wrap(err, "write output")
}

func runLittleEndianToHex(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("le-to-hex", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	decimalValue := fs.String("value", "", "decimal input value")
	numberOfBytes := fs.Int("bytes", 0, "declared number of bytes")
	if err := fs.Parse(args); err != nil {
		return errors.Wrap(err, "parse flags")
	}

	convertedValue, err := converter.LittleEndianDecimalToHex(*decimalValue, *numberOfBytes)
	if err != nil {
		return errors.Wrap(err, "convert little-endian decimal to hex")
	}

	_, err = fmt.Fprintln(out, convertedValue)
	return errors.Wrap(err, "write output")
}

func runBigEndianToHex(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("be-to-hex", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	decimalValue := fs.String("value", "", "decimal input value")
	numberOfBytes := fs.Int("bytes", 0, "declared number of bytes")
	if err := fs.Parse(args); err != nil {
		return errors.Wrap(err, "parse flags")
	}

	convertedValue, err := converter.BigEndianDecimalToHex(*decimalValue, *numberOfBytes)
	if err != nil {
		return errors.Wrap(err, "convert big-endian decimal to hex")
	}

	_, err = fmt.Fprintln(out, convertedValue)
	return errors.Wrap(err, "write output")
}
