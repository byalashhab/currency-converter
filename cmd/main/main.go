package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/bylashhab/currency-converter/internal/controllers"
	"github.com/bylashhab/currency-converter/internal/repository"
	"github.com/joho/godotenv"
)

func main() {

	err := godotenv.Load()

	if err != nil {
		log.Fatal(err)
	}

	server := http.NewServeMux()

	storage, err := repository.NewStorage()

	if err != nil {
		log.Fatal(err)
	}

	apiServer := controllers.NewApiServer(server, storage)

	apiServer.Server.HandleFunc("POST /currency", apiServer.AddNewCurrencyHandler)
	apiServer.Server.HandleFunc("GET /currency", apiServer.GetAllCurrenciesHandler)
	apiServer.Server.HandleFunc("GET /convert", apiServer.ConvertHandler)

	fmt.Println("Server listening on port: 42069")
	http.ListenAndServe(":42069", apiServer.Server)
}
