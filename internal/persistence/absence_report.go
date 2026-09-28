package persistence

import (
	"absence-plugin/internal/models"
	"fmt"
	"strings"
)

func (r *AbsenceRepo) FindAbsenceReportRows(filter models.AbsenceReportFilter) ([]*models.AbsenceReportRow, error) {
	var (
		args  []any
		where []string
	)

	addArg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}

	where = append(where, "1=1")

	if p := strings.TrimSpace(filter.DateFrom); p != "" {
		where = append(where, "a.date_to >= "+addArg(p)+"::timestamp")
	}
	if p := strings.TrimSpace(filter.DateTo); p != "" {
		where = append(where, "a.date_from <= "+addArg(p)+"::timestamp")
	}
	if p := strings.TrimSpace(filter.Type); p != "" {
		where = append(where, "a.application_type = "+addArg(p))
	}
	if p := strings.TrimSpace(filter.Status); p != "" {
		where = append(where, "a.application_status = "+addArg(p))
	} else {
		where = append(where, "a.application_status IN ('approved', 'rejected')")
	}
	if p := strings.TrimSpace(filter.GroupCode); p != "" {
		where = append(where, `EXISTS (
			SELECT 1 FROM user_positions up2
			WHERE up2.user_id = a.student_id
			  AND up2.status = 'active'
			  AND up2.group_code = `+addArg(p)+`
		)`)
	}

	query := `
		SELECT
			a.id,
			a.student_id,
			u.full_name                                       AS student_full_name,
			COALESCE(up.group_code, '')                       AS group_code,
			COALESCE(up.group_name, '')                       AS group_name,
			COALESCE(up.faculty_name, '')                     AS faculty_name,
			COALESCE(up.program_name, '')                     AS program_name,
			a.application_type,
			a.date_from,
			a.date_to,
			GREATEST(
				EXTRACT(EPOCH FROM (a.date_to::timestamp - a.date_from::timestamp)) / 86400 + 1,
				0
			)::int                                            AS days,
			a.application_status,
			COALESCE(a.rejection_reason, '')                  AS rejection_reason,
			COALESCE(a.comment, '')                           AS comment,
			a.create_time
		FROM absences a
		JOIN users u ON u.id = a.student_id
		LEFT JOIN LATERAL (
			SELECT up.group_code, up.group_name, up.faculty_name, up.program_name
			FROM user_positions up
			WHERE up.user_id = a.student_id
			  AND up.status = 'active'
			ORDER BY up.id DESC
			LIMIT 1
		) up ON TRUE
		WHERE ` + strings.Join(where, "\n  AND ") + `
		ORDER BY a.create_time DESC
	`

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query absence report: %w", err)
	}
	defer rows.Close()

	result := make([]*models.AbsenceReportRow, 0)
	for rows.Next() {
		var row models.AbsenceReportRow
		if err := rows.Scan(
			&row.ID,
			&row.StudentID,
			&row.StudentFullName,
			&row.GroupCode,
			&row.GroupName,
			&row.FacultyName,
			&row.ProgramName,
			&row.Type,
			&row.DateFrom,
			&row.DateTo,
			&row.Days,
			&row.Status,
			&row.RejectionReason,
			&row.Comment,
			&row.CreateTime,
		); err != nil {
			return nil, fmt.Errorf("scan absence report: %w", err)
		}
		result = append(result, &row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate absence report: %w", err)
	}

	return result, nil
}
