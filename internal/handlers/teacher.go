package handlers

import (
	"absence-plugin/internal/models"
	"absence-plugin/internal/usecases"
	"strconv"

	wasmplugin "github.com/SuperBotForge/sdk/go-sdk"
)

type TeacherHandler struct {
	cat             *wasmplugin.Catalog
	studentUseCases *usecases.StudentUseCases
	absenceUseCases *usecases.AbsenceUseCase
}

func NewTeacherHandler(
	cat *wasmplugin.Catalog,
	studentUseCases *usecases.StudentUseCases,
	absenceUseCases *usecases.AbsenceUseCase,
) *TeacherHandler {
	return &TeacherHandler{
		cat:             cat,
		studentUseCases: studentUseCases,
		absenceUseCases: absenceUseCases,
	}
}

func (th *TeacherHandler) FindStudents(ctx *wasmplugin.CallbackContext) ([]models.UserKeyboardView, error) {
	groupCode := ctx.Params["group_code"]
	studentName := ctx.Params["student_fullname"]

	students, err := th.studentUseCases.FindStudents(groupCode, studentName)
	if err != nil {
		return nil, nil
	}

	return students, nil
}

func (th *TeacherHandler) FindAbsencesByStudent(ctx *wasmplugin.CallbackContext) ([]*models.Absence, error) {
	studentID := ctx.Params["selected_student_id"]
	id, _ := strconv.ParseInt(studentID, 10, 64)

	dateFrom := ctx.Params["filter_date_from"]
	dateTo := ctx.Params["filter_date_to"]

	absences, err := th.absenceUseCases.FindByStudentAndDatePeriod(id, dateFrom, dateTo)
	if err != nil {
		return nil, err
	}

	return absences, nil
}
