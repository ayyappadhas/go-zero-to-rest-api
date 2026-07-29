package repository

import (
	"errors"

	"github.com/example/go-chi-student-api-workshop/internal/model"
)

var ErrNotFound = errors.New("student not found")

type StudentRepository interface {
	All() ([]model.Student, error)
	Get(id int) (model.Student, error)
	Create(s model.Student) (model.Student, error)
	Update(s model.Student) (model.Student, error)
	Delete(id int) error
}
