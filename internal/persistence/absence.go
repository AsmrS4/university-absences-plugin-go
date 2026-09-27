package persistence

import (
	"absence-plugin/internal/models"
	"database/sql"
	"errors"
	"fmt"
	"strings"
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
            student_id, application_type, date_from, date_to, comment, application_status
        ) VALUES ($1, $2, $3, $4, $5, $6)
        RETURNING id
    `, a.StudentID, a.Type, a.DateFrom, a.DateTo, a.Comment, a.Status).Scan(&id)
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

func (r *AbsenceRepo) FindByID(ID int64) (*models.AbsenceJSON, error) {
	var a models.AbsenceJSON
	err := r.db.QueryRow(`
		SELECT a.id, a.student_id, a.application_type, a.date_from, a.date_to,
		       COALESCE(a.related_to, 0) as related_to, a.application_status,
		       COALESCE(a.rejection_reason, '') as rejection_reason, 
			   COALESCE(a.comment, '') as comment, a.create_time,
			   COALESCE(u.full_name, '') as student_fullname
		FROM absences a
		LEFT JOIN users u ON a.student_id = u.id
		WHERE a.id = $1`, ID).Scan(
		&a.ID,
		&a.StudentID,
		&a.Type,
		&a.DateFrom,
		&a.DateTo,
		&a.RelatedTo,
		&a.Status,
		&a.RejectionReason,
		&a.Comment,
		&a.CreateTime,
		&a.StudentFullname,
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
		AND date_to >= CURRENT_DATE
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
	_, err := r.db.Exec(`UPDATE absences SET application_status = 'recalled' WHERE id = $1 and application_status = 'pending'`, id)
	return err
}

func (r *AbsenceRepo) FindAbsenceByParams(params models.FilterParams) ([]*models.AbsenceJSON, error) {
	var (
		args  []any
		where []string
	)

	addArg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}

	where = append(where, "a.application_status = 'pending'")

	if p := strings.TrimSpace(params.FullName); p != "" {
		where = append(where, "u.full_name ILIKE "+addArg("%"+p+"%"))
	}

	if p := strings.TrimSpace(params.GroupCode); p != "" {
		where = append(where, `EXISTS (
			SELECT 1
			FROM user_positions up
			WHERE up.user_id = a.student_id
			AND up.nationality_type = 'domestic'
			AND up.status = 'active'
			AND up.group_code = `+addArg(p)+`
		)`)
	}

	if p := strings.TrimSpace(params.Type); p != "" {
		where = append(where, "a.application_type = "+addArg(p))
	}

	size := params.Size
	if size <= 0 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	page := params.Page
	if page < 0 {
		page = 0
	}
	offset := page * size

	query := `
		SELECT
			a.id,
			a.student_id,
			u.full_name,
			a.application_type,
			a.date_from,
			a.date_to,
			COALESCE(a.related_to, 0)         AS related_to,
			a.application_status,
			COALESCE(a.rejection_reason, '')  AS rejection_reason,
			a.create_time
		FROM absences a
		JOIN users u ON u.id = a.student_id
		WHERE ` + strings.Join(where, "\n  AND ") + `
		ORDER BY a.create_time DESC
		LIMIT ` + addArg(size) + ` OFFSET ` + addArg(offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query absences: %w", err)
	}
	defer rows.Close()

	absences := make([]*models.AbsenceJSON, 0)
	for rows.Next() {
		var a models.AbsenceJSON
		if err := rows.Scan(
			&a.ID,
			&a.StudentID,
			&a.StudentFullname,
			&a.Type,
			&a.DateFrom,
			&a.DateTo,
			&a.RelatedTo,
			&a.Status,
			&a.RejectionReason,
			&a.CreateTime,
		); err != nil {
			return nil, fmt.Errorf("scan absence: %w", err)
		}
		absences = append(absences, &a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate absences: %w", err)
	}
	return absences, nil
}

func (r *AbsenceRepo) FindAbsenceToExtend(params models.FilterParams) ([]*models.AbsenceJSON, error) {
	var (
		args  []any
		where []string
	)

	addArg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}

	where = append(where, "a.application_status = 'pending' AND a.related_to IS NOT NULL AND a.related_to != 0")

	if p := strings.TrimSpace(params.FullName); p != "" {
		where = append(where, "u.full_name ILIKE "+addArg("%"+p+"%"))
	}

	if p := strings.TrimSpace(params.GroupCode); p != "" {
		where = append(where, `EXISTS (
			SELECT 1
			FROM user_positions up
			WHERE up.user_id = a.student_id
			AND up.status = 'active'
			AND up.group_code = `+addArg(p)+`
		)`)
	}

	if p := strings.TrimSpace(params.Type); p != "" {
		where = append(where, "a.application_type = "+addArg(p))
	}

	size := params.Size
	if size <= 0 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	page := params.Page
	if page < 0 {
		page = 0
	}
	offset := page * size

	query := `
		SELECT
			a.id,
			a.student_id,
			u.full_name,
			a.application_type,
			a.date_from,
			a.date_to,
			COALESCE(a.related_to, 0)         AS related_to,
			a.application_status,
			COALESCE(a.rejection_reason, '')  AS rejection_reason,
			a.create_time
		FROM absences a
		JOIN users u ON u.id = a.student_id
		WHERE ` + strings.Join(where, "\n  AND ") + `
		ORDER BY a.create_time DESC
		LIMIT ` + addArg(size) + ` OFFSET ` + addArg(offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query absences: %w", err)
	}
	defer rows.Close()

	absences := make([]*models.AbsenceJSON, 0)
	for rows.Next() {
		var a models.AbsenceJSON
		if err := rows.Scan(
			&a.ID,
			&a.StudentID,
			&a.StudentFullname,
			&a.Type,
			&a.DateFrom,
			&a.DateTo,
			&a.RelatedTo,
			&a.Status,
			&a.RejectionReason,
			&a.CreateTime,
		); err != nil {
			return nil, fmt.Errorf("scan absence: %w", err)
		}
		absences = append(absences, &a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate absences: %w", err)
	}
	return absences, nil
}

func (r *AbsenceRepo) FindForeignAbsenceByParams(params models.FilterParams) ([]*models.AbsenceJSON, error) {
	var (
		args  []any
		where []string
	)

	addArg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}

	where = append(where, "a.application_status = 'pending'")

	if p := strings.TrimSpace(params.FullName); p != "" {
		where = append(where, "u.full_name ILIKE "+addArg("%"+p+"%"))
	}

	if p := strings.TrimSpace(params.GroupCode); p != "" {
		where = append(where, `EXISTS (
			SELECT 1
			FROM user_positions up
			WHERE up.user_id = a.student_id
			AND up.nationality_type = 'foreign'
			AND up.status = 'active'
			AND up.group_code = `+addArg(p)+`
		)`)
	}

	if p := strings.TrimSpace(params.Type); p != "" {
		where = append(where, "a.application_type = "+addArg(p))
	}

	size := params.Size
	if size <= 0 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	page := params.Page
	if page < 0 {
		page = 0
	}
	offset := page * size

	query := `
		SELECT
			a.id,
			a.student_id,
			u.full_name,
			a.application_type,
			a.date_from,
			a.date_to,
			COALESCE(a.related_to, 0)         AS related_to,
			a.application_status,
			COALESCE(a.rejection_reason, '')  AS rejection_reason,
			a.create_time
		FROM absences a
		JOIN users u ON u.id = a.student_id
		WHERE ` + strings.Join(where, "\n  AND ") + `
		ORDER BY a.create_time DESC
		LIMIT ` + addArg(size) + ` OFFSET ` + addArg(offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query absences: %w", err)
	}
	defer rows.Close()

	absences := make([]*models.AbsenceJSON, 0)
	for rows.Next() {
		var a models.AbsenceJSON
		if err := rows.Scan(
			&a.ID,
			&a.StudentID,
			&a.StudentFullname,
			&a.Type,
			&a.DateFrom,
			&a.DateTo,
			&a.RelatedTo,
			&a.Status,
			&a.RejectionReason,
			&a.CreateTime,
		); err != nil {
			return nil, fmt.Errorf("scan absence: %w", err)
		}
		absences = append(absences, &a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate absences: %w", err)
	}
	return absences, nil
}

func (r *AbsenceRepo) FindAbsenceHistoryByParams(params models.FilterParams) ([]*models.AbsenceJSON, error) {
	var (
		args  []any
		where []string
	)

	addArg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}

	where = append(where, "a.application_status IN ('approved', 'rejected')")

	if p := strings.TrimSpace(params.FullName); p != "" {
		where = append(where, "u.full_name ILIKE "+addArg("%"+p+"%"))
	}

	if p := strings.TrimSpace(params.GroupCode); p != "" {
		where = append(where, `EXISTS (
			SELECT 1
			FROM user_positions up
			WHERE up.user_id = a.student_id
			AND up.status = 'active'
			AND up.group_code = `+addArg(p)+`
		)`)
	}

	if p := strings.TrimSpace(params.Type); p != "" {
		where = append(where, "a.application_type = "+addArg(p))
	}

	size := params.Size
	if size <= 0 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	page := params.Page
	if page < 0 {
		page = 0
	}
	offset := page * size

	query := `
		SELECT
			a.id,
			a.student_id,
			u.full_name,
			a.application_type,
			a.date_from,
			a.date_to,
			COALESCE(a.related_to, 0)         AS related_to,
			a.application_status,
			COALESCE(a.rejection_reason, '')  AS rejection_reason,
			a.create_time
		FROM absences a
		JOIN users u ON u.id = a.student_id
		WHERE ` + strings.Join(where, "\n  AND ") + `
		ORDER BY a.create_time DESC
		LIMIT ` + addArg(size) + ` OFFSET ` + addArg(offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query absences: %w", err)
	}
	defer rows.Close()

	absences := make([]*models.AbsenceJSON, 0)
	for rows.Next() {
		var a models.AbsenceJSON
		if err := rows.Scan(
			&a.ID,
			&a.StudentID,
			&a.StudentFullname,
			&a.Type,
			&a.DateFrom,
			&a.DateTo,
			&a.RelatedTo,
			&a.Status,
			&a.RejectionReason,
			&a.CreateTime,
		); err != nil {
			return nil, fmt.Errorf("scan absence: %w", err)
		}
		absences = append(absences, &a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate absences: %w", err)
	}
	return absences, nil
}

func (r *AbsenceRepo) FindAbsenceAttachments(id int64) ([]models.AbsenceAttachment, error) {
	rows, err := r.db.Query(`
		SELECT id, file_id, file_name, mime_type, file_type, uploaded_at
		FROM absence_attachments
		WHERE application_id = $1
		ORDER BY uploaded_at DESC
	`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var attachments []models.AbsenceAttachment
	for rows.Next() {
		var att models.AbsenceAttachment
		err := rows.Scan(
			&att.ID,
			&att.FileID,
			&att.FileName,
			&att.MIMEType,
			&att.FileType,
			&att.UploadedAt,
		)
		if err != nil {
			return nil, err
		}
		attachments = append(attachments, att)
	}
	return attachments, rows.Err()
}

func (r *AbsenceRepo) Approve(id int64) error {
	_, err := r.db.Exec(`UPDATE absences SET application_status = 'approved' WHERE id = $1`, id)
	return err
}

func (r *AbsenceRepo) Reject(id int64, reason string) error {
	_, err := r.db.Exec(`UPDATE absences SET application_status = 'rejected', rejection_reason = $2 WHERE id = $1`, id)
	return err
}
