package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/example/go-chi-student-api-workshop/internal/router"
)

func dsn() string {
	if v := os.Getenv("DATABASE_URL"); v != "" {
		return v
	}
	return "postgres://student:student@localhost:5432/studentdb?sslmode=disable"
}

func main() {
	db, err := sql.Open("pgx", dsn())
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("ping db: %v", err)
	}

	r := router.New(db)
	log.Println("Server started at :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
