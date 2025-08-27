package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/bylashhab/currency-converter/internal"
)

func (s *ApiServer) AddNewCurrencyHandler(w http.ResponseWriter, r *http.Request) {

	var Request internal.Currency

	err := json.NewDecoder(r.Body).Decode(&Request)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	err = s.Storage.CreateNewCurrency(&Request)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	fmt.Fprint(w, "currency created successfully")
}

func (s *ApiServer) GetAllCurrenciesHandler(w http.ResponseWriter, r *http.Request) {

	currencies, err := s.Storage.GetAllCurrencies()

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(currencies)
}

func (s *ApiServer) ConvertHandler(w http.ResponseWriter, r *http.Request) {
	queryParams := r.URL.Query()

	from := queryParams.Get("from")
	to := queryParams.Get("to")
	amount := queryParams.Get("amount")

	if from == "" || to == "" || amount == "" {
		http.Error(w, "from, to and amount are required", http.StatusBadRequest)
		return
	}

	if from != "USD" || to != "USD" {
		http.Error(w, "conversion only supported from and to USD", http.StatusBadRequest)
		return
	}

	amount64, err := strconv.ParseFloat(amount, 64)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if from == "USD" {
		currency, err := s.Storage.GetByCurrencyId(to)

		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		newAmount := amount64 * (1 / currency.ExchangeRate)

		fmt.Fprintf(w, "New amount: %v", newAmount)
		return
	}

	currency, err := s.Storage.GetByCurrencyId(from)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	newAmount := amount64 * currency.ExchangeRate

	fmt.Fprintf(w, "New amount: %v", newAmount)
}
