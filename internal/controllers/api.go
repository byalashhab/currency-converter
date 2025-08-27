package controllers

import (
	"net/http"

	"github.com/bylashhab/currency-converter/internal/repository"
)

type ApiServer struct {
	Server  *http.ServeMux
	Storage repository.StorageContract
}

func NewApiServer(server *http.ServeMux, storage repository.StorageContract) *ApiServer {
	return &ApiServer{
		Server:  server,
		Storage: storage,
	}
}
