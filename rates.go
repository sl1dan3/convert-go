package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"time"
)

const endpoint = "https://open.er-api.com/v6/latest/RUB"

type dailyRates struct {
	Result  string                 `json:"result"`
	Base    string                 `json:"base_code"`
	Updated int64                  `json:"time_last_update_unix"`
	Rates   map[string]json.Number `json:"rates"`
}

func getRate(client *http.Client, code string) (*big.Rat, string, error) {
	resp, err := client.Get(endpoint)
	if err != nil {
		return nil, "", fmt.Errorf("could not fetch the rate. Check your internet connection: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("rate service returned HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, "", fmt.Errorf("could not read the response: %w", err)
	}
	var data dailyRates
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, "", fmt.Errorf("invalid JSON from the rate service: %w", err)
	}
	if data.Result != "success" || data.Base != "RUB" || data.Updated <= 0 {
		return nil, "", fmt.Errorf("invalid response from the rate service")
	}
	// API показывает, сколько единиц иностранной валюты дают за 1 RUB.
	rate, ok := parseNumber(data.Rates[code].String())
	if !ok || rate.Sign() <= 0 {
		return nil, "", fmt.Errorf("missing or invalid rate for %s", code)
	}
	date := time.Unix(data.Updated, 0).UTC().Format("02.01.2006 15:04 UTC")
	return rate, date, nil
}
