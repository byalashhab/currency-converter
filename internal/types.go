package internal

type Currency struct {
	Id           string  `json:"id"`
	CurrencyID   string  `json:"currencyID"`
	ExchangeRate float64 `json:"exchangeRate"`
}
