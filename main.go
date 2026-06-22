package main

import (
	"database/sql"
	"os"

	"fmt"

	"log"

	"net/http"

	"strings"

	"github.com/joho/godotenv"

	_ "github.com/lib/pq"
)

// variável global para manter a conexão com o banco

var ConexaoDB *sql.DB

func main() {

	var err error

	err = godotenv.Load()

	if err != nil {

		log.Fatal("Erro de chave")

	}

	//configuração do banco

	dbUser := os.Getenv("DB_USER")
	dbPass := os.Getenv("DB_PASS")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_NAME")

	if dbUser == "" ||
		dbPass == "" ||
		dbHost == "" ||
		dbPort == "" ||
		dbName == "" {

		log.Fatal("Variáveis de ambiente não configuradas")
	}
	// monta a string de conexão no formato PostgreSQL

	connString := fmt.Sprintf(

		"postgres://%s:%s@%s:%s/%s?sslmode=require",

		dbUser, dbPass, dbHost, dbPort, dbName,
	)

	// abrindo a conexão

	ConexaoDB, err = sql.Open("postgres", connString)

	if err != nil {

		log.Fatalf("Erro ao abrir conexão com o banco: %v\n", err)

	}

	// garante que a conexão será fechada quando o programa encerrar

	defer ConexaoDB.Close()

	// testa se o banco está acessível

	err = ConexaoDB.Ping()

	if err != nil {

		log.Fatalf("Erro ao conectar (ping) no banco: %v\n", err)

	}

	fmt.Println("Conexão ativa com o Banco de Dados")

	// rotas http

	http.HandleFunc("/l/", redirecionarHandler)

	fmt.Println("Servidor rodando em http://localhost:8080")

	// inicia o servidor HTTP

	log.Fatal(http.ListenAndServe(":8080", nil))

}

// hanfler de redirecionamento

func redirecionarHandler(w http.ResponseWriter, r *http.Request) {

	if r.URL.Path == "/favicon.ico" {

		return

	}

	// pega o ID do link vindo na URL: /l/123 -> "123"

	idLink := strings.TrimPrefix(r.URL.Path, "/l/")

	idLink = strings.Trim(idLink, "/")

	idLink = strings.TrimSpace(idLink)

	// valida se o ID foi informado

	if idLink == "" {

		http.Error(w, "ID do link não fornecido", http.StatusBadRequest)

		return

	}

	// busca a URL final no banco

	var urlFinal string

	err := ConexaoDB.QueryRow(

		"SELECT url_afiliado_final FROM produtos_links WHERE id_link = $1",

		idLink,
	).Scan(&urlFinal)

	// se não encontrar o link

	if err != nil {

		log.Printf("Erro real do bando %v\n", err)

		http.Error(w, "Link promocional não encontrado", http.StatusNotFound)

		return

	}

	// registra o click

	_, err = ConexaoDB.Exec(

		"INSERT INTO cliques_log (id_link) VALUES ($1)",

		idLink,
	)

	if err != nil {

		// não interrompe o fluxo, apenas registra o erro no log

		log.Printf("AVISO: falha ao registrar clique %s: %v\n", idLink, err)

	}

	// redireciona o cliente

	http.Redirect(w, r, urlFinal, http.StatusSeeOther)

}
