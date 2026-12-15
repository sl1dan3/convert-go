package main

import (
	"bufio"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

const separator = "========================================================"

const help = `ConvertGo — currency converter powered by ExchangeRate-API
Usage: convert-go [AMOUNT FROM TO]
Supported pairs: RUB ↔ USD and RUB ↔ EUR.

Examples:
  convert-go                 (interactive menu)
  convert-go 5000 RUB USD
  convert-go 100 EUR RUB
  convert-go 12,50 USD RUB
  convert-go --help`

func main() {
	client := &http.Client{Timeout: 10 * time.Second}
	args := os.Args[1:]
	if len(args) == 0 {
		var err error
		args, err = menu(os.Stdin, os.Stdout)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Input error:", err)
			fmt.Fprintln(os.Stderr, separator)
			os.Exit(1)
		}
		if args == nil {
			return
		}
	}
	result, err := run(args, client)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		fmt.Fprintln(os.Stderr, separator)
		os.Exit(1)
	}
	fmt.Println(result)
}

func menu(in io.Reader, out io.Writer) ([]string, error) {
	fmt.Fprint(out, `Welcome to ConvertGo!

What would you like to convert?
  1. RUB → USD
  2. USD → RUB
  3. RUB → EUR
  4. EUR → RUB
  0. Exit
`)

	input := bufio.NewScanner(in)
	var from, to string
	for from == "" {
		fmt.Fprint(out, "Choose an option (0-4): ")
		if !input.Scan() {
			return nil, input.Err()
		}
		fmt.Fprintln(out, separator)
		switch strings.TrimSpace(input.Text()) {
		case "1":
			from, to = "RUB", "USD"
		case "2":
			from, to = "USD", "RUB"
		case "3":
			from, to = "RUB", "EUR"
		case "4":
			from, to = "EUR", "RUB"
		case "0":
			return nil, nil
		default:
			fmt.Fprintln(out, "Invalid option. Please try again.")
		}
	}

	for {
		fmt.Fprintf(out, "Enter the amount in %s: ", from)
		if !input.Scan() {
			return nil, input.Err()
		}
		fmt.Fprintln(out, separator)
		amount := strings.TrimSpace(input.Text())
		if decimal.MatchString(amount) {
			return []string{amount, from, to}, nil
		}
		fmt.Fprintln(out, "Enter a non-negative number, such as 5000 or 12.50.")
	}
}

// Используем точные дроби, чтобы округлить только итоговую сумму.
var decimal = regexp.MustCompile(`^[0-9]+([.,][0-9]+)?$`)

func parseNumber(s string) (*big.Rat, bool) {
	if !decimal.MatchString(s) {
		return nil, false
	}
	return new(big.Rat).SetString(strings.ReplaceAll(s, ",", "."))
}

func run(args []string, client *http.Client) (string, error) {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		return help, nil
	}
	if len(args) != 3 {
		return "", fmt.Errorf("expected an amount and two currency codes. Run convert-go --help for examples")
	}
	amount, ok := parseNumber(args[0])
	if !ok {
		return "", fmt.Errorf("invalid amount. Enter a non-negative number, such as 12.50")
	}
	from, to := strings.ToUpper(args[1]), strings.ToUpper(args[2])
	var code string
	switch {
	case from == "RUB" && (to == "USD" || to == "EUR"):
		code = to
	case to == "RUB" && (from == "USD" || from == "EUR"):
		code = from
	default:
		return "", fmt.Errorf("unsupported pair %s → %s. Supported pairs: RUB ↔ USD and RUB ↔ EUR", from, to)
	}
	rate, date, err := getRate(client, code)
	if err != nil {
		return "", err
	}
	result := new(big.Rat)
	if from == "RUB" {
		result.Mul(amount, rate)
	} else {
		result.Quo(amount, rate)
	}
	return fmt.Sprintf("%s %s = %s %s\nRate updated: %s\nSource: ExchangeRate-API (https://www.exchangerate-api.com)\n"+separator, args[0], from, result.FloatString(2), to, date), nil
}
