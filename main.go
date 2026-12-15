package main

import (
	"bufio"
	"fmt"
	"math/big"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

const help = `ConvertGo — конвертер валют по данным ExchangeRate-API
Использование: convert-go СУММА ИЗ В
Поддерживаются RUB ↔ USD и RUB ↔ EUR.

Примеры:
  convert-go                 (ввод по подсказке)
  convert-go 5000 RUB USD
  convert-go 100 EUR RUB
  convert-go 12,50 usd rub
  convert-go --help`

func main() {
	client := &http.Client{Timeout: 10 * time.Second}
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Print("Введите сумму и валюты (например, 5000 RUB USD): ")
		input := bufio.NewScanner(os.Stdin)
		if !input.Scan() {
			if err := input.Err(); err != nil {
				fmt.Fprintln(os.Stderr, "Ошибка ввода:", err)
				os.Exit(1)
			}
			return
		}
		args = strings.Fields(input.Text())
	}
	result, err := run(args, client)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка:", err)
		os.Exit(1)
	}
	fmt.Println(result)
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
		return "", fmt.Errorf("ожидаются сумма и две валюты. Примеры: convert-go --help")
	}
	amount, ok := parseNumber(args[0])
	if !ok {
		return "", fmt.Errorf("неверная сумма. Введите неотрицательное число, например 12,50")
	}
	from, to := strings.ToUpper(args[1]), strings.ToUpper(args[2])
	var code string
	switch {
	case from == "RUB" && (to == "USD" || to == "EUR"):
		code = to
	case to == "RUB" && (from == "USD" || from == "EUR"):
		code = from
	default:
		return "", fmt.Errorf("неподдерживаемая пара %s → %s. Доступны RUB ↔ USD и RUB ↔ EUR", from, to)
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
	return fmt.Sprintf("%s %s = %s %s\nДата курса: %s\nИсточник: ExchangeRate-API (https://www.exchangerate-api.com)", args[0], from, result.FloatString(2), to, date), nil
}
