package router

import (
	"database/sql"

	"github.com/go-chi/chi/v5"

	"github.com/example/go-chi-student-api-workshop/internal/handler"
	"github.com/example/go-chi-student-api-workshop/internal/repository"
	"github.com/example/go-chi-student-api-workshop/internal/service"
)

func New(db *sql.DB) *chi.Mux {
	r := chi.NewRouter()
	repo := repository.NewPostgresRepository(db)
	svc := service.New(repo)
	h := handler.NewStudentHandler(svc)
	sh := handler.NewStatusHandler()

	r.Get("/status", sh.Status)
	r.Get("/students", h.List)
	r.Post("/students", h.Create)
	r.Get("/students/{id}", h.Get)
	r.Put("/students/{id}", h.Update)
	r.Delete("/students/{id}", h.Delete)
	return r
}
