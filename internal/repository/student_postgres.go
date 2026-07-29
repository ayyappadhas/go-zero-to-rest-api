package repository

import (
	"database/sql"
	"errors"

	"github.com/example/go-chi-student-api-workshop/internal/model"
)

type PostgresRepository struct{ db *sql.DB }

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) All() ([]model.Student, error) {
	rows, err := r.db.Query(`SELECT id, name, department, cgpa FROM students ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	students := []model.Student{}
	for rows.Next() {
		var s model.Student
		if err := rows.Scan(&s.ID, &s.Name, &s.Department, &s.CGPA); err != nil {
			return nil, err
		}
		students = append(students, s)
	}
	return students, rows.Err()
}

func (r *PostgresRepository) Get(id int) (model.Student, error) {
	var s model.Student
	err := r.db.QueryRow(`SELECT id, name, department, cgpa FROM students WHERE id = $1`, id).
		Scan(&s.ID, &s.Name, &s.Department, &s.CGPA)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Student{}, ErrNotFound
	}
	return s, err
}

func (r *PostgresRepository) Create(s model.Student) (model.Student, error) {
	err := r.db.QueryRow(
		`INSERT INTO students (name, department, cgpa) VALUES ($1, $2, $3) RETURNING id`,
		s.Name, s.Department, s.CGPA,
	).Scan(&s.ID)
	return s, err
}

func (r *PostgresRepository) Update(s model.Student) (model.Student, error) {
	res, err := r.db.Exec(
		`UPDATE students SET name = $1, department = $2, cgpa = $3 WHERE id = $4`,
		s.Name, s.Department, s.CGPA, s.ID,
	)
	if err != nil {
		return model.Student{}, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return model.Student{}, err
	}
	if n == 0 {
		return model.Student{}, ErrNotFound
	}
	return s, nil
}

func (r *PostgresRepository) Delete(id int) error {
	res, err := r.db.Exec(`DELETE FROM students WHERE id = $1`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
