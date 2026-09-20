package usecases

import (
	"absence-plugin/internal/enums"
	"absence-plugin/internal/exceptions"
	"absence-plugin/internal/models"
	"absence-plugin/internal/persistence"
	"database/sql"
	"time"

	wasmplugin "github.com/SuperBotForge/sdk/go-sdk"
)

type StudentUseCases struct {
	db       *sql.DB
	repo     *persistence.AbsenceRepo
	userRepo *persistence.UserRepo
}

func NewStudentUseCases(db *sql.DB, absRepo *persistence.AbsenceRepo, userRepo *persistence.UserRepo) *StudentUseCases {
	return &StudentUseCases{db: db, repo: absRepo, userRepo: userRepo}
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
		FullName:      info.FullName,
		ExternalID:    info.ExternalID,
		TsuAccountsID: info.TsuAccountsID,
		TsuLinked:     info.TsuLinked,
		IsTeacher:     info.IsTeacher,
		IsStudent:     info.IsStudent,
		IsDeanOffice:  info.IsDeanOffice,
	}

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

func (uc *StudentUseCases) SaveAbsenceRequest(ctx *wasmplugin.EventContext, req models.CreateAbsenceRequest) (int64, error) {

	absence := &models.Absence{
		StudentID: req.StudentID,
		Type:      req.AbsenceType,
		DateFrom:  req.DateFrom,
		DateTo:    req.DateTo,
		Status:    enums.Pending,
	}

	tx, err := uc.db.Begin()
	if err != nil {
		return 0, err
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	absenceID, err := uc.repo.SaveAbsenceTx(tx, absence)
	if err != nil {
		return 0, err
	}

	if len(req.Files) > 0 {
		attachments := make([]models.AbsenceAttachment, len(req.Files))
		now := time.Now().Format(time.RFC3339)
		for i, f := range req.Files {
			url, err := ctx.FileURL(f.ID)
			if err != nil {
				exceptions.LogError(ctx, err)
			}
			attachments[i] = models.AbsenceAttachment{
				ApplicationID: absenceID,
				FileID:        f.ID,
				FileName:      f.Name,
				MIMEType:      f.MIMEType,
				FileType:      f.FileType,
				StorageURL:    url,
				UploadedAt:    now,
			}
		}
		if err := uc.repo.SaveAbsenceAttachmentsTx(tx, absenceID, attachments); err != nil {
			return 0, err
		}
	}

	if err = tx.Commit(); err != nil {
		return 0, err
	}

	return absenceID, nil
}

func (uc *StudentUseCases) GetAbsences(ctx *wasmplugin.CallbackContext) ([]*models.Absence, error) {
	studentID := ctx.UserID
	absences, err := uc.repo.FindAbsencesByStudent(studentID)

	if err != nil {
		return nil, err
	}

	return absences, nil
}

func (uc *StudentUseCases) GetApproved(ctx *wasmplugin.CallbackContext) ([]*models.Absence, error) {
	studentID := ctx.UserID
	absences, err := uc.repo.FindApprovedAbsencesByStudent(studentID)

	if err != nil {
		return nil, err
	}

	return absences, nil
}

func (uc *StudentUseCases) GetAbsenceDetails(id int64) (*models.Absence, error) {
	absence, err := uc.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return absence, nil
}

func (uc *StudentUseCases) RecallAbsenceRequest(id int64) error {
	if err := uc.repo.RecallAbsence(id); err != nil {
		return err
	}
	return nil
}
