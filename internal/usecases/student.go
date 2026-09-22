package usecases

import (
	"absence-plugin/internal/exceptions"
	"absence-plugin/internal/models"
	"absence-plugin/internal/persistence"
	"database/sql"
	"fmt"
	"strings"

	wasmplugin "github.com/SuperBotForge/sdk/go-sdk"
)

type StudentUseCases struct {
	db       *sql.DB
	userRepo *persistence.UserRepo
}

func NewStudentUseCases(db *sql.DB, userRepo *persistence.UserRepo) *StudentUseCases {
	return &StudentUseCases{db: db, userRepo: userRepo}
}

func (uc *StudentUseCases) SaveOrUpdateStudent(ctx *wasmplugin.EventContext) error {
	userID := ctx.Messenger.UserID
	users, err := ctx.GetUsersInfo([]int64{userID})

	if err != nil {
		return err
	}
	if len(users) == 0 {
		return err
	}

	info := users[0]

	if info.TsuAccountsID == "" || !info.TsuLinked {
		return err
	}
	if info.IsDeanOffice {
		return err
	}
	if info.IsTeacher {
		return err
	}

	isStudent := false
	for _, pos := range info.Positions {
		if pos.PositionType == "student" {
			isStudent = true
			break
		}
	}
	if !isStudent {
		return err
	}

	user := &models.User{
		ID:            info.ID,
		FullName:      strings.TrimSpace(info.FullName),
		ExternalID:    info.ExternalID,
		TsuAccountsID: info.TsuAccountsID,
		TsuLinked:     info.TsuLinked,
		IsTeacher:     info.IsTeacher,
		IsStudent:     isStudent,
		IsDeanOffice:  info.IsDeanOffice,
	}
	ctx.Log(fmt.Sprintf("userInfo = %+v", user))

	var positions []models.UserPosition
	for _, pos := range info.Positions {
		positions = append(positions, models.UserPosition{
			UserID:          info.ID,
			PositionType:    pos.PositionType,
			Status:          pos.Status,
			NationalityType: pos.NationalityType,
			FacultyName:     pos.FacultyName,
			DepartmentName:  pos.DepartmentName,
			ProgramName:     pos.ProgramName,
			StreamName:      pos.StreamName,
			GroupCode:       pos.GroupCode,
			GroupName:       pos.GroupName,
		})
	}

	_, err = uc.userRepo.SaveOrUpdateUser(user, positions)

	if err != nil {
		exceptions.LogError(ctx, err)
		return nil
	}
	return nil
}

func (uc *StudentUseCases) FindStudents(groupCode string, studentName string) ([]models.UserKeyboardView, error) {
	students, err := uc.userRepo.FindByGroupCodeAndName(groupCode, strings.TrimSpace(studentName))
	if err != nil {
		return nil, err
	}
	return students, nil
}
