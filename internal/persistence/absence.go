package persistence

import (
	"absence-plugin/internal/models"
	"database/sql"
	"errors"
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

func (r *AbsenceRepo) FindByID(ID int64) (*models.Absence, error) {
	var a models.Absence
	err := r.db.QueryRow(`
		SELECT id, student_id, application_type, date_from, date_to,
		       COALESCE(related_to, 0) as related_to, application_status,
		       COALESCE(rejection_reason, '') as rejection_reason, create_time
		FROM absences
		WHERE id = $1
	`, ID).Scan(
		&a.ID,
		&a.StudentID,
		&a.Type,
		&a.DateFrom,
		&a.DateTo,
		&a.RelatedTo,
		&a.Status,
		&a.RejectionReason,
		&a.CreateTime,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("find absence by id: %w", err)
	}
	return &a, nil
}

func (r *AbsenceRepo) FindAbsencesByStudent(studentID int64) ([]*models.Absence, error) {
	rows, err := r.db.Query(`
		SELECT id, student_id, application_type, date_from, date_to,
		       COALESCE(related_to, 0) as related_to, application_status,
		       COALESCE(rejection_reason, '') as rejection_reason, create_time
		FROM absences
		WHERE student_id = $1 AND application_status = 'pending'
		ORDER BY create_time DESC
	`, studentID)
	if err != nil {
		return nil, fmt.Errorf("query absences: %w", err)
	}
	defer rows.Close()

	var absences []*models.Absence
	for rows.Next() {
		var a models.Absence
		err := rows.Scan(
			&a.ID,
			&a.StudentID,
			&a.Type,
			&a.DateFrom,
			&a.DateTo,
			&a.RelatedTo,
			&a.Status,
			&a.RejectionReason,
			&a.CreateTime,
		)
		if err != nil {
			return nil, fmt.Errorf("scan absence: %w", err)
		}
		absences = append(absences, &a)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration: %w", err)
	}

	return absences, nil
}

func (r *AbsenceRepo) FindApprovedAbsencesByStudent(studentID int64) ([]*models.Absence, error) {
	rows, err := r.db.Query(`
		SELECT id, student_id, application_type, date_from, date_to,
		       COALESCE(related_to, 0) as related_to, application_status,
		       COALESCE(rejection_reason, '') as rejection_reason, create_time
		FROM absences
		WHERE student_id = $1 AND application_status = 'approved'
		ORDER BY create_time DESC
	`, studentID)
	if err != nil {
		return nil, fmt.Errorf("query absences: %w", err)
	}
	defer rows.Close()

	var absences []*models.Absence
	for rows.Next() {
		var a models.Absence
		err := rows.Scan(
			&a.ID,
			&a.StudentID,
			&a.Type,
			&a.DateFrom,
			&a.DateTo,
			&a.RelatedTo,
			&a.Status,
			&a.RejectionReason,
			&a.CreateTime,
		)
		if err != nil {
			return nil, fmt.Errorf("scan absence: %w", err)
		}
		absences = append(absences, &a)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration: %w", err)
	}

	return absences, nil
}

func (r *AbsenceRepo) FindApprovedAbsencesByStudentAndPeriod(studentID int64, dateFrom string, dateTo string) ([]*models.Absence, error) {
	rows, err := r.db.Query(`
		SELECT id, student_id, application_type, date_from, date_to,
		       COALESCE(related_to, 0) as related_to, application_status,
		       COALESCE(rejection_reason, '') as rejection_reason, create_time
		FROM absences
		WHERE student_id = $1 AND application_status = 'approved'
		AND date_from <= $3 AND date_to >= $2
		ORDER BY create_time DESC LIMIT 10
	`, studentID, dateFrom, dateTo)
	if err != nil {
		return nil, fmt.Errorf("query absences: %w", err)
	}
	defer rows.Close()

	var absences []*models.Absence
	for rows.Next() {
		var a models.Absence
		err := rows.Scan(
			&a.ID,
			&a.StudentID,
			&a.Type,
			&a.DateFrom,
			&a.DateTo,
			&a.RelatedTo,
			&a.Status,
			&a.RejectionReason,
			&a.CreateTime,
		)
		if err != nil {
			return nil, fmt.Errorf("scan absence: %w", err)
		}
		absences = append(absences, &a)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration: %w", err)
	}

	return absences, nil
}

func (r *AbsenceRepo) RecallAbsence(id int64) error {
	_, err := r.db.Exec(`UPDATE absences SET application_status = 'recalled' WHERE id = $1`, id)
	return err
}

func (r *AbsenceRepo) FindAbsenceByParams(params models.FilterParams) ([]*models.Absence, error) {
	return nil, nil
}

func (r *AbsenceRepo) FindForeignAbsenceByParams(params models.FilterParams) ([]*models.Absence, error) {
	return nil, nil
}

func (r *AbsenceRepo) FindAbsenceHistoryByParams(params models.FilterParams) ([]*models.Absence, error) {
	return nil, nil
}
