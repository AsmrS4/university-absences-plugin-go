package persistence

import (
	"absence-plugin/internal/models"
	"database/sql"
	"fmt"
)

type AbsenceRepo struct {
	db *sql.DB
}

func NewAbsenceRepo(db *sql.DB) *AbsenceRepo {
	return &AbsenceRepo{db: db}
}

func (r *AbsenceRepo) SaveAbsenceTx(tx *sql.Tx, a *models.Absence) (int64, error) {
	var id int64
	err := tx.QueryRow(`
        INSERT INTO absences (
            student_id, application_type, date_from, date_to, application_status
        ) VALUES ($1, $2, $3, $4, $5)
        RETURNING id
    `, a.StudentID, a.Type, a.DateFrom, a.DateTo, a.Status).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("insert absence: %w", err)
	}
	return id, nil
}

func (r *AbsenceRepo) SaveAbsenceAttachmentsTx(tx *sql.Tx, absenceID int64, attachments []models.AbsenceAttachment) error {
	if len(attachments) == 0 {
		return nil
	}
	for _, att := range attachments {
		_, err := tx.Exec(`
            INSERT INTO absence_attachments (
                application_id, file_id, file_name, mime_type, file_type, storage_url, uploaded_at
            ) VALUES ($1, $2, $3, $4, $5, $6, $7)
        `, absenceID, att.FileID, att.FileName, att.MIMEType, att.FileType, att.StorageURL, att.UploadedAt)
		if err != nil {
			return fmt.Errorf("insert absence attachment: %w", err)
		}
	}
	return nil
}
