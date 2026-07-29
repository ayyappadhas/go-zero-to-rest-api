package service

import (
	"github.com/example/go-chi-student-api-workshop/internal/model"
	"github.com/example/go-chi-student-api-workshop/internal/repository"
)

type StudentService struct{ repo repository.StudentRepository }

func New(repo repository.StudentRepository) *StudentService {
	return &StudentService{repo: repo}
}

func (s *StudentService) All() ([]model.Student, error) {
	return s.repo.All()
}

func (s *StudentService) Get(id int) (model.Student, error) {
	return s.repo.Get(id)
}

func (s *StudentService) Create(st model.Student) (model.Student, error) {
	return s.repo.Create(st)
}

func (s *StudentService) Update(st model.Student) (model.Student, error) {
	return s.repo.Update(st)
}

func (s *StudentService) Delete(id int) error {
	return s.repo.Delete(id)
}
