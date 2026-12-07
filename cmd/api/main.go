package main

import (
	"database/sql"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"os"

	"API_08/internal/handlers"
	"API_08/internal/middleware"
	"API_08/internal/models"

	_ "modernc.org/sqlite"
)

func main() {
	middleware.APIKey = os.Getenv("API_KEY")
	if middleware.APIKey == "" {
		log.Println("Defina a variável de ambiente API_KEY antes de iniciar o servidor.")
		log.Println(`Exemplo 1: $env:API_KEY="sua-chave-secreta"; go run .\cmd\api\main.go ou export API_KEY="sua-chave-secreta"; go run cmd/api/main.go`)
		log.Println(`Exemplo 2: $env:API_KEY="sua-chave-secreta"; .\bin\api.exe ou export API_KEY="sua-chave-secreta"; start bin/api.exe`)
		fmt.Println("Pressione Enter para fechar...")
		fmt.Scanln()
		os.Exit(1)
	}

	if err := os.MkdirAll("logs", 0o755); err != nil { // d1🛠️ Cria a pasta de log se não existir
		log.Fatal("Erro ao criar a pasta de log: ", err)
	}

	logFile, err := os.OpenFile(middleware.RequestLogPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		log.Fatal("Erro ao abrir o arquivo de log: ", err)
	}
	defer logFile.Close()

	requestLogger := slog.New(slog.NewJSONHandler(io.MultiWriter(logFile, os.Stdout), &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	models.DB, err = sql.Open("sqlite", models.DBPath)
	if err != nil {
		log.Fatal("Erro ao abrir o banco de dados: ", err)
	}

	defer func() {
		if models.DB != nil {
			_ = models.DB.Close()
		}
	}()

	if err := models.DB.Ping(); err != nil {
		log.Fatal("Erro ao conectar ao banco de dados (Ping falhou): ", err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", handlers.Home)
	mux.HandleFunc("GET /carros", handlers.Listar)
	mux.HandleFunc("GET /carros/{id}", handlers.Buscar)
	mux.HandleFunc("POST /carros", middleware.RequireAPIKey(handlers.Adicionar))
	mux.HandleFunc("DELETE /carros/{id}", middleware.RequireAPIKey(handlers.Deletar))
	mux.HandleFunc("PUT /carros/{id}", middleware.RequireAPIKey(handlers.Atualizar))
	mux.HandleFunc("PATCH /carros/{id}", middleware.RequireAPIKey(handlers.AtualizarParcial))
	mux.HandleFunc("POST /reset", middleware.RequireAPIKey(handlers.Reset))
	mux.HandleFunc("GET /openapi.yaml", handlers.OpenAPI)
	mux.HandleFunc("GET /docs", handlers.Docs)

	fmt.Println("Servidor ativo em: http://localhost:8080/")
	fmt.Println("Documentação em: http://localhost:8080/docs")
	fmt.Println("Log de requisições em:", middleware.RequestLogPath)
	fmt.Println("Pressione CTRL + C no terminal para desligar o servidor.")

	// d1⚙️1 log.Fatal(http.ListenAndServe("localhost:8080", middleware.RequestLog(requestLogger, mux))) // Para rodar localmente

	// d1⚙️2 Para rodar no Docker. O Docker mapeia a porta 8080 do container para a porta 8080 do host.
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := "0.0.0.0:" + port
	//log.Fatal(http.ListenAndServe(addr, middleware.RequestLog(requestLogger, mux))) // Subistituído para a linha abaixo para adicionar o middleware CORS
	log.Fatal(http.ListenAndServe(addr, middleware.CORS(middleware.RequestLog(requestLogger, mux)))) // d2🔧2 Adiciona o middleware CORS para permitir chamadas
}
