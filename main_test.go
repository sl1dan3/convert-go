package main

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

// Подменяем HTTP-запрос локальным ответом без выхода в сеть.
type fakeAPI struct {
	status int
	body   string
}

func (api fakeAPI) RoundTrip(req *http.Request) (*http.Response, error) {
	if api.status == 0 {
		return nil, errors.New("network unavailable")
	}
	return &http.Response{StatusCode: api.status, Body: io.NopCloser(strings.NewReader(api.body))}, nil
}

const sample = `{"result":"success","base_code":"RUB","time_last_update_unix":1797292951,"rates":{"USD":0.0125,"EUR":0.01}}`

func TestConversions(t *testing.T) {
	client := &http.Client{Transport: fakeAPI{200, sample}}
	for _, tc := range []struct{ args, want string }{
		{"5000 rub UsD", "62.50 USD"},
		{"1,25 USD RUB", "100.00 RUB"},
		{"12.50 RUB eur", "0.13 EUR"},
		{"100 EUR RUB", "10000.00 RUB"},
	} {
		got, err := run(strings.Fields(tc.args), client)
		if err != nil || !strings.Contains(got, "= "+tc.want+"\n") || !strings.Contains(got, "15.12.2026 00:02 UTC") || !strings.Contains(got, "Source: ExchangeRate-API (https://www.exchangerate-api.com)") || !strings.HasSuffix(got, "\n"+separator) {
			t.Errorf("%s: %q, %v", tc.args, got, err)
		}
	}
}

func TestArguments(t *testing.T) {
	for _, args := range []string{"", "1 RUB", "-1 RUB USD", "1,2.3 RUB USD", "NaN RUB EUR", "10 USD EUR", "10 RUB RUB", "10 GBP RUB"} {
		if _, err := run(strings.Fields(args), nil); err == nil {
			t.Errorf("ожидалась ошибка для %q", args)
		}
	}
	if got, err := run([]string{"--help"}, nil); err != nil || got != help {
		t.Error("не работает справка")
	}
}

func TestAPIErrors(t *testing.T) {
	for _, api := range []fakeAPI{
		{0, ""}, {429, ""}, {200, "<html>"}, {200, "{}"},
		{200, strings.Replace(sample, "RUB", "USD", 1)},
		{200, strings.Replace(sample, "USD", "GBP", 1)},
		{200, strings.Replace(sample, "0.0125", "0", 1)},
		{200, strings.Replace(sample, "1797292951", "0", 1)},
	} {
		if _, err := run([]string{"1", "RUB", "USD"}, &http.Client{Transport: api}); err == nil {
			t.Errorf("ожидалась ошибка для %v", api)
		}
	}
}

func TestMenu(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"1\n5000\n", "5000 RUB USD"},
		{"2\n10,50\n", "10,50 USD RUB"},
		{"3\n0\n", "0 RUB EUR"},
		{"4\n12.50\n", "12.50 EUR RUB"},
		{"9\n2\n-1\n25\n", "25 USD RUB"},
		{"0\n", ""},
		{"1\n", ""},
	} {
		var out strings.Builder
		args, err := menu(strings.NewReader(tc.input), &out)
		if strings.Count(out.String(), separator) != strings.Count(tc.input, "\n") {
			t.Errorf("expected one separator per input line: %q", out.String())
		}
		if err != nil || strings.Join(args, " ") != tc.want || !strings.Contains(out.String(), "Welcome to ConvertGo!") {
			t.Errorf("ввод %q: %v, %v, %s", tc.input, args, err, out.String())
		}
		if len(args) > 0 && !strings.Contains(out.String(), "Enter the amount in "+args[1]) {
			t.Errorf("нет подсказки с исходной валютой: %s", out.String())
		}
	}
}
