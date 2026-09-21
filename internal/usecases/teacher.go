package usecases

import (
	"absence-plugin/internal/models"
	"absence-plugin/internal/persistence"
	"database/sql"
)

type TeacherUseCases struct {
	db          *sql.DB
	absenceRepo *persistence.AbsenceRepo
	userRepo    *persistence.UserRepo
}

func NewTeacherUseCases(db *sql.DB, absenceRepo *persistence.AbsenceRepo, userRepo *persistence.UserRepo) *TeacherUseCases {
	return &TeacherUseCases{db: db, absenceRepo: absenceRepo, userRepo: userRepo}
}

func (tuc *TeacherUseCases) FindStudentAbsences() ([]*models.Absence, error) {
	return nil, nil
}
