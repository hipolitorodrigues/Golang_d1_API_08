package models

import (
	"database/sql"
	"encoding/json"
	"net/http"
)

var DB *sql.DB

const (
	DBPath    = "data/database_estudo_ii.db"
	DBBKPPath = "data/database_estudo_ii-BKP.db"
)

type Carro struct {
	ID     int    `json:"id"`
	Marca  string `json:"marca"`
	Modelo string `json:"modelo"`
	Ano    int    `json:"ano"`
}

type CarroPatch struct {
	Marca  *string `json:"marca"`
	Modelo *string `json:"modelo"`
	Ano    *int    `json:"ano"`
}

type ErroJSON struct {
	Mensagem string `json:"erro"`
}

func ResponderJSON(w http.ResponseWriter, status int, dados any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(dados)
}
