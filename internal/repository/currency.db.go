package repository

import (
	"database/sql"
	"errors"

	"github.com/bylashhab/currency-converter/internal"
)

func (s *Storage) CreateNewCurrency(currency *internal.Currency) error {
	query := "INSERT INTO currency VALUES($1, $2, $3)"

	_, err := s.DB.Query(query, currency.Id, currency.CurrencyID, currency.ExchangeRate)

	if err != nil {
		return err
	}

	return nil
}

func (s *Storage) GetByCurrencyId(currencyId string) (*internal.Currency, error) {
	query := "SELECT * FROM currency where currency_id = $1"

	row := s.DB.QueryRow(query, currencyId)

	var currency internal.Currency

	err := row.Scan(
		&currency.Id,
		&currency.CurrencyID,
		&currency.ExchangeRate,
	)

	if err == sql.ErrNoRows {
		return nil, errors.New("currency not found")
	} else if err != nil {
		return nil, err
	}

	return &currency, nil
}

func (s *Storage) GetAllCurrencies() ([]*internal.Currency, error) {
	query := "SELECT * FROM currency"

	rows, err := s.DB.Query(query)

	if err != nil {
		return nil, err
	}

	var currencies []*internal.Currency

	for rows.Next() {

		var currency internal.Currency

		err := rows.Scan(
			&currency.Id,
			&currency.CurrencyID,
			&currency.ExchangeRate,
		)

		if err != nil {
			return nil, err
		}

		currencies = append(currencies, &currency)
	}

	return currencies, nil
}
