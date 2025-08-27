package repository

import (
	"database/sql"
	"errors"
	"os"

	"github.com/bylashhab/currency-converter/internal"
	_ "github.com/lib/pq"
)

type StorageContract interface {
	CreateNewCurrency(currency *internal.Currency) error
	GetByCurrencyId(currencyId string) (*internal.Currency, error)
	GetAllCurrencies() ([]*internal.Currency, error)
}

type Storage struct {
	DB *sql.DB
}

func NewStorage() (StorageContract, error) {

	dbUrl := os.Getenv("DATABASE_URL")

	if dbUrl == "" {
		return nil, errors.New("db url not found")
	}

	db, err := sql.Open("postgres", dbUrl)

	if err != nil {
		return nil, err
	}

	return &Storage{
		DB: db,
	}, nil
}
