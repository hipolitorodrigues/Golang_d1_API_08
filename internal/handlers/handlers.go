package handlers

import (
	"database/sql"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"

	"API_08/internal/models"
)

//go:embed openapi.yaml
var openapiYAML []byte

func Home(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "API de Carros - Página Home")
}

func Listar(w http.ResponseWriter, r *http.Request) {
	parametro_marca := r.URL.Query().Get("marca")
	var result = []models.Carro{}

	var rows *sql.Rows
	var err error

	if parametro_marca == "" {
		rows, err = models.DB.Query("SELECT ID, Marca, Modelo, Ano FROM lista_carros")
	} else {
		rows, err = models.DB.Query("SELECT ID, Marca, Modelo, Ano FROM lista_carros WHERE LOWER(Marca) = LOWER(?)", parametro_marca)
	}

	if err != nil {
		models.ResponderJSON(w, http.StatusInternalServerError, models.ErroJSON{Mensagem: "Erro ao consultar o banco de dados."})
		return
	}

	defer rows.Close()

	for rows.Next() {
		var c models.Carro
		if err := rows.Scan(&c.ID, &c.Marca, &c.Modelo, &c.Ano); err != nil {
			models.ResponderJSON(w, http.StatusInternalServerError, models.ErroJSON{Mensagem: "Erro ao ler os dados do carro."})
			return
		}

		result = append(result, c)
	}

	models.ResponderJSON(w, http.StatusOK, result)
}

func Buscar(w http.ResponseWriter, r *http.Request) {
	id_str := r.PathValue("id")
	id, err := strconv.Atoi(id_str)

	if err != nil {
		models.ResponderJSON(w, http.StatusBadRequest, models.ErroJSON{Mensagem: "ID inválido! Digite um número inteiro."})
		return
	}

	var c models.Carro
	err = models.DB.QueryRow("SELECT ID, Marca, Modelo, Ano FROM lista_carros WHERE ID = ?", id).Scan(&c.ID, &c.Marca, &c.Modelo, &c.Ano)

	if err == sql.ErrNoRows {
		models.ResponderJSON(w, http.StatusNotFound, models.ErroJSON{Mensagem: "Carro não encontrado!"})
		return
	}

	if err != nil {
		models.ResponderJSON(w, http.StatusInternalServerError, models.ErroJSON{Mensagem: "Erro ao consultar o banco de dados."})
		return
	}

	models.ResponderJSON(w, http.StatusOK, c)
}

func Adicionar(w http.ResponseWriter, r *http.Request) {
	var c models.Carro
	err := json.NewDecoder(r.Body).Decode(&c)

	if err != nil {
		models.ResponderJSON(w, http.StatusBadRequest, models.ErroJSON{Mensagem: "Formato de JSON inválido"})
		return
	}

	result, err := models.DB.Exec(
		"INSERT INTO lista_carros (Marca, Modelo, Ano) VALUES (?, ?, ?)",
		c.Marca, c.Modelo, c.Ano,
	)

	if err != nil {
		models.ResponderJSON(w, http.StatusInternalServerError, models.ErroJSON{Mensagem: "Erro ao salvar o carro no banco de dados."})
		return
	}

	id, _ := result.LastInsertId()
	c.ID = int(id)

	models.ResponderJSON(w, http.StatusCreated, c)
}

func Deletar(w http.ResponseWriter, r *http.Request) {
	id_str := r.PathValue("id")
	id, err := strconv.Atoi(id_str)

	if err != nil {
		models.ResponderJSON(w, http.StatusBadRequest, models.ErroJSON{Mensagem: "ID inválido! Digite um número inteiro."})
		return
	}

	var c models.Carro
	err = models.DB.QueryRow("SELECT ID, Marca, Modelo, Ano FROM lista_carros WHERE ID = ?", id).Scan(&c.ID, &c.Marca, &c.Modelo, &c.Ano)

	if err == sql.ErrNoRows {
		models.ResponderJSON(w, http.StatusNotFound, models.ErroJSON{Mensagem: "Carro não encontrado!"})
		return
	}

	if err != nil {
		models.ResponderJSON(w, http.StatusInternalServerError, models.ErroJSON{Mensagem: "Erro ao consultar o banco de dados."})
		return
	}

	_, err = models.DB.Exec("DELETE FROM lista_carros WHERE ID = ?", id)

	if err != nil {
		models.ResponderJSON(w, http.StatusInternalServerError, models.ErroJSON{Mensagem: "Erro ao remover o carro do banco de dados."})
		return
	}

	models.ResponderJSON(w, http.StatusOK, c)
}

func Atualizar(w http.ResponseWriter, r *http.Request) {
	id_str := r.PathValue("id")
	id, err := strconv.Atoi(id_str)

	if err != nil {
		models.ResponderJSON(w, http.StatusBadRequest, models.ErroJSON{Mensagem: "ID inválido! Digite um número inteiro."})
		return
	}

	var c models.Carro
	err = json.NewDecoder(r.Body).Decode(&c)

	if err != nil {
		models.ResponderJSON(w, http.StatusBadRequest, models.ErroJSON{Mensagem: "Formato de JSON inválido"})
		return
	}

	if strings.TrimSpace(c.Marca) == "" || strings.TrimSpace(c.Modelo) == "" || c.Ano <= 0 {
		models.ResponderJSON(w, http.StatusBadRequest, models.ErroJSON{Mensagem: "Os campos marca, modelo e ano são obrigatórios e válidos."})
		return
	}

	result, err := models.DB.Exec(
		"UPDATE lista_carros SET Marca = ?, Modelo = ?, Ano = ? WHERE ID = ?",
		c.Marca, c.Modelo, c.Ano, id,
	)

	if err != nil {
		models.ResponderJSON(w, http.StatusInternalServerError, models.ErroJSON{Mensagem: "Erro ao atualizar o carro no banco de dados."})
		return
	}

	affected_lines, _ := result.RowsAffected()
	if affected_lines == 0 {
		models.ResponderJSON(w, http.StatusNotFound, models.ErroJSON{Mensagem: "Carro não encontrado!"})
		return
	}
	c.ID = id

	models.ResponderJSON(w, http.StatusOK, c)
}

func AtualizarParcial(w http.ResponseWriter, r *http.Request) {
	id_str := r.PathValue("id")
	id, err := strconv.Atoi(id_str)

	if err != nil {
		models.ResponderJSON(w, http.StatusBadRequest, models.ErroJSON{Mensagem: "ID inválido! Digite um número inteiro."})
		return
	}

	var c models.Carro
	err = models.DB.QueryRow("SELECT ID, Marca, Modelo, Ano FROM lista_carros WHERE ID = ?", id).Scan(&c.ID, &c.Marca, &c.Modelo, &c.Ano)

	if err == sql.ErrNoRows {
		models.ResponderJSON(w, http.StatusNotFound, models.ErroJSON{Mensagem: "Carro não encontrado!"})
		return
	}

	if err != nil {
		models.ResponderJSON(w, http.StatusInternalServerError, models.ErroJSON{Mensagem: "Erro ao consultar o banco de dados."})
		return
	}

	var p models.CarroPatch
	err = json.NewDecoder(r.Body).Decode(&p)

	if err != nil {
		models.ResponderJSON(w, http.StatusBadRequest, models.ErroJSON{Mensagem: "Formato de JSON inválido"})
		return
	}

	if p.Marca == nil && p.Modelo == nil && p.Ano == nil {
		models.ResponderJSON(w, http.StatusBadRequest, models.ErroJSON{Mensagem: "Envie ao menos um campo (marca, modelo ou ano) para atualizar."})
		return
	}

	if p.Marca != nil {
		if strings.TrimSpace(*p.Marca) == "" {
			models.ResponderJSON(w, http.StatusBadRequest, models.ErroJSON{Mensagem: "O campo marca não pode ficar vazio."})
			return
		}

		c.Marca = *p.Marca
	}

	if p.Modelo != nil {
		if strings.TrimSpace(*p.Modelo) == "" {
			models.ResponderJSON(w, http.StatusBadRequest, models.ErroJSON{Mensagem: "O campo modelo não pode ficar vazio."})
			return
		}

		c.Modelo = *p.Modelo
	}

	if p.Ano != nil {
		if *p.Ano <= 0 {
			models.ResponderJSON(w, http.StatusBadRequest, models.ErroJSON{Mensagem: "O campo ano deve ser maior que zero."})
			return
		}

		c.Ano = *p.Ano
	}

	_, err = models.DB.Exec(
		"UPDATE lista_carros SET Marca = ?, Modelo = ?, Ano = ? WHERE ID = ?",
		c.Marca, c.Modelo, c.Ano, id,
	)

	if err != nil {
		models.ResponderJSON(w, http.StatusInternalServerError, models.ErroJSON{Mensagem: "Erro ao atualizar o carro no banco de dados."})
		return
	}

	models.ResponderJSON(w, http.StatusOK, c)
}

func OpenAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(openapiYAML)
}

func Docs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = fmt.Fprint(w, `<!DOCTYPE html>
<html lang="pt-BR">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>API de Carros - Docs</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    window.ui = SwaggerUIBundle({
      url: "/openapi.yaml",
      dom_id: "#swagger-ui",
      persistAuthorization: true
    });
  </script>
</body>
</html>`)
}

func Reset(w http.ResponseWriter, r *http.Request) {
	if models.DB != nil {
		if err := models.DB.Close(); err != nil {
			models.ResponderJSON(w, http.StatusInternalServerError, models.ErroJSON{Mensagem: "Erro ao fechar o banco de dados."})
			return
		}
		models.DB = nil
	}

	dados, err := os.ReadFile(models.DBBKPPath)
	if err != nil {
		models.ResponderJSON(w, http.StatusInternalServerError, models.ErroJSON{Mensagem: "Erro ao ler o backup do banco de dados."})
		return
	}

	if err := os.WriteFile(models.DBPath, dados, 0o644); err != nil {
		models.ResponderJSON(w, http.StatusInternalServerError, models.ErroJSON{Mensagem: "Erro ao restaurar o banco de dados."})
		return
	}

	novoDB, err := sql.Open("sqlite", models.DBPath)
	if err != nil {
		models.ResponderJSON(w, http.StatusInternalServerError, models.ErroJSON{Mensagem: "Erro ao reabrir o banco de dados."})
		return
	}

	if err := novoDB.Ping(); err != nil {
		_ = novoDB.Close()
		models.ResponderJSON(w, http.StatusInternalServerError, models.ErroJSON{Mensagem: "Erro ao conectar ao banco restaurado."})
		return
	}

	models.DB = novoDB
	models.ResponderJSON(w, http.StatusOK, map[string]string{
		"mensagem": "Banco de dados restaurado a partir do backup.",
	})
}
