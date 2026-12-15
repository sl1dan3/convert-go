package main

import (
	"bufio"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"os"
	"regexp"
	"slices"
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
	args := os.Args[1:]
	var err error
	if len(args) == 0 {
		args, err = menu(os.Stdin, os.Stdout)
		if err == nil && args == nil {
			return
		}
	}
	var result string
	if err == nil {
		result, err = run(args, &http.Client{Timeout: 10 * time.Second})
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		fmt.Fprintln(os.Stderr, separator)
		os.Exit(1)
	}
	fmt.Println(result)
}

type pair struct {
	from, to string
}

var pairs = []pair{
	{"RUB", "USD"},
	{"USD", "RUB"},
	{"RUB", "EUR"},
	{"EUR", "RUB"},
}

func menu(in io.Reader, out io.Writer) ([]string, error) {
	fmt.Fprintln(out, "Welcome to ConvertGo!\n\nWhat would you like to convert?")
	options := make(map[string]pair)
	for i, p := range pairs {
		number := fmt.Sprint(i + 1)
		options[number] = p
		fmt.Fprintf(out, "  %s. %s → %s\n", number, p.from, p.to)
	}
	fmt.Fprintln(out, "  0. Exit")

	input := bufio.NewScanner(in)
	var selected pair
	for {
		if selected.from == "" {
			fmt.Fprintf(out, "Choose an option (0-%d): ", len(pairs))
		} else {
			fmt.Fprintf(out, "Enter the amount in %s: ", selected.from)
		}
		if !input.Scan() {
			return nil, input.Err()
		}
		fmt.Fprintln(out, separator)
		answer := strings.TrimSpace(input.Text())

		if selected.from == "" {
			if answer == "0" {
				return nil, nil
			}
			var ok bool
			selected, ok = options[answer]
			if !ok {
				fmt.Fprintln(out, "Invalid option. Please try again.")
			}
			continue
		}
		if decimal.MatchString(answer) {
			return []string{answer, selected.from, selected.to}, nil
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
	if !slices.Contains(pairs, pair{from, to}) {
		return "", fmt.Errorf("unsupported pair %s → %s. Supported pairs: RUB ↔ USD and RUB ↔ EUR", from, to)
	}
	code := from
	if from == "RUB" {
		code = to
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
