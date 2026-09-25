package usecases

import (
	"absence-plugin/internal/enums"
	"absence-plugin/internal/exceptions"
	"absence-plugin/internal/models"
	"absence-plugin/internal/persistence"
	"absence-plugin/internal/utils"
	"database/sql"
	"time"

	wasmplugin "github.com/SuperBotForge/sdk/go-sdk"
)

type AbsenceUseCase struct {
	db   *sql.DB
	repo *persistence.AbsenceRepo
}

func NewAbsenceUseCase(db *sql.DB, repo *persistence.AbsenceRepo) *AbsenceUseCase {
	return &AbsenceUseCase{db: db, repo: repo}
}

func (uc *AbsenceUseCase) SaveAbsenceRequest(ctx *wasmplugin.EventContext, req models.CreateAbsenceRequest) (int64, error) {

	absence := &models.Absence{
		StudentID: req.StudentID,
		Type:      req.AbsenceType,
		DateFrom:  req.DateFrom,
		DateTo:    req.DateTo,
		Comment:   req.Comment,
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

func (uc *AbsenceUseCase) GetAbsences(ctx *wasmplugin.CallbackContext) ([]*models.Absence, error) {
	studentID := ctx.UserID
	absences, err := uc.repo.FindAbsencesByStudent(studentID)

	if err != nil {
		return nil, err
	}

	return absences, nil
}

func (uc *AbsenceUseCase) GetApproved(ctx *wasmplugin.CallbackContext) ([]*models.Absence, error) {
	studentID := ctx.UserID
	absences, err := uc.repo.FindApprovedAbsencesByStudent(studentID)

	if err != nil {
		return nil, err
	}

	return absences, nil
}

func (uc *AbsenceUseCase) GetAbsenceDetails(id int64) (*models.AbsenceJSON, error) {
	absence, err := uc.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return absence, nil
}

func (uc *AbsenceUseCase) RecallAbsenceRequest(id int64) error {
	if err := uc.repo.RecallAbsence(id); err != nil {
		return err
	}
	return nil
}

func (uc *AbsenceUseCase) ExtendAbsenceRequest(id int64) error {
	if err := uc.repo.ExtendAbsence(id); err != nil {
		return err
	}
	return nil
}

func (uc *AbsenceUseCase) FindByStudentAndDatePeriod(studentID int64, dateFrom string, dateTo string) ([]*models.Absence, error) {
	dateFrom, _ = utils.ConvertDate(dateFrom)
	dateTo, _ = utils.ConvertDate(dateTo)

	absences, err := uc.repo.FindApprovedAbsencesByStudentAndPeriod(studentID, dateFrom, dateTo)

	if err != nil {
		return nil, err
	}

	return absences, nil
}
