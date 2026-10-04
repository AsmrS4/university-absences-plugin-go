package persistence

import (
	"absence-plugin/internal/models"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type UserRepo struct {
	db *sql.DB
}

func NewUserRepo(db *sql.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) SaveOrUpdateUser(user *models.User, positions []models.UserPosition) (bool, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return false, fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	var existing models.User
	var exists bool
	err = tx.QueryRow(`SELECT id, full_name, external_id, tsu_accounts_id, tsu_linked,
        is_teacher, is_student, is_dean_office, updated_at
        FROM users WHERE id = $1`, user.ID).Scan(
		&existing.ID, &existing.FullName, &existing.ExternalID, &existing.TsuAccountsID,
		&existing.TsuLinked, &existing.IsTeacher, &existing.IsStudent, &existing.IsDeanOffice,
		&existing.UpdatedAt,
	)
	if err == nil {
		exists = true
	} else if err != sql.ErrNoRows {
		return false, fmt.Errorf("check user exists: %w", err)
	}

	changed := false
	if exists {
		if existing.FullName != user.FullName ||
			existing.ExternalID != user.ExternalID ||
			existing.TsuAccountsID != user.TsuAccountsID ||
			existing.TsuLinked != user.TsuLinked ||
			existing.IsTeacher != user.IsTeacher ||
			existing.IsStudent != user.IsStudent ||
			existing.IsDeanOffice != user.IsDeanOffice {
			changed = true
		}
	} else {
		changed = true
	}

	positionsChanged := r.positionsChanged(tx, user.ID, positions)
	if positionsChanged {
		changed = true
	}

	if changed {
		now := time.Now().Format(time.RFC3339)

		if exists {
			_, err = tx.Exec(`UPDATE users SET full_name = $1, external_id = $2, tsu_accounts_id = $3,
                tsu_linked = $4, is_teacher = $5, is_student = $6, is_dean_office = $7, updated_at = $8
                WHERE id = $9`,
				user.FullName, user.ExternalID, user.TsuAccountsID, user.TsuLinked,
				user.IsTeacher, user.IsStudent, user.IsDeanOffice, now, user.ID)
		} else {
			_, err = tx.Exec(`INSERT INTO users(id, full_name, external_id, tsu_accounts_id,
                tsu_linked, is_teacher, is_student, is_dean_office, updated_at)
                VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
				user.ID, user.FullName, user.ExternalID, user.TsuAccountsID, user.TsuLinked,
				user.IsTeacher, user.IsStudent, user.IsDeanOffice, now)
		}
		if err != nil {
			return false, fmt.Errorf("save user: %w", err)
		}

		if positionsChanged {
			_, err = tx.Exec(`DELETE FROM user_positions WHERE user_id = $1`, user.ID)
			if err != nil {
				return false, fmt.Errorf("delete old positions: %w", err)
			}

			for _, pos := range positions {
				_, err = tx.Exec(`INSERT INTO user_positions(user_id, position_type, status,
                    nationality_type, faculty_name, department_name,
                    program_name, stream_name, group_code, group_name)
                    VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
					user.ID, pos.PositionType, pos.Status, pos.NationalityType, pos.FacultyName,
					pos.DepartmentName, pos.ProgramName, pos.StreamName, pos.GroupCode, pos.GroupName)
				if err != nil {
					return false, fmt.Errorf("insert position: %w", err)
				}
			}
		}
	}

	if err = tx.Commit(); err != nil {
		return false, fmt.Errorf("commit tx: %w", err)
	}

	return changed, nil
}

func (r *UserRepo) FindStudentDetails(id int64) (*models.StudentDetails, error) {
	query := `
		SELECT 
			u.user_id,
			u.status,
			u.faculty_name,
			u.position_type,
			u.nationality_type,
			u.group_code
		FROM user_positions u
		WHERE u.user_id = $1
		AND u.position_type = 'student' LIMIT 1
	`

	var details models.StudentDetails
	err := r.db.QueryRow(query, id).Scan(
		&details.StudentID,
		&details.Status,
		&details.FacultyName,
		&details.PositionType,
		&details.NationalityType,
		&details.GroupCode,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &details, nil
}

func (r *UserRepo) FindStudent(fullName string) ([]models.UserShort, error) {
	query := `
	SELECT u.id, u.full_name
	FROM users u
	WHERE u.full_name ILIKE '%' || $1 || '%'
  	AND u.is_student = TRUE
  	AND EXISTS (
      SELECT 1
      FROM user_positions up
      WHERE up.user_id = u.id
        AND up.status = 'active'
    )
	ORDER BY u.full_name ASC LIMIT 10;
	`
	rows, err := r.db.Query(query, fullName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []models.UserShort
	for rows.Next() {
		var student models.UserShort
		err := rows.Scan(
			&student.UserID,
			&student.FullName,
		)
		if err != nil {
			return nil, err
		}
		students = append(students, student)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return students, nil
}

func (r *UserRepo) FindByGroupCodeAndName(groupCode string, studentName string) ([]models.UserShort, error) {
	query := `
	SELECT u.id, u.full_name
	FROM users u
	WHERE u.full_name ILIKE '%' || $1 || '%'
  	AND u.is_student = TRUE
  	AND EXISTS (
      SELECT 1
      FROM user_positions up
      WHERE up.user_id = u.id
        AND up.status = 'active'
        AND up.group_code = $2
		)
	ORDER BY u.full_name ASC LIMIT 10;
	`
	rows, err := r.db.Query(query, studentName, groupCode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []models.UserShort
	for rows.Next() {
		var student models.UserShort
		err := rows.Scan(
			&student.UserID,
			&student.FullName,
		)
		if err != nil {
			return nil, err
		}
		students = append(students, student)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return students, nil
}

func (r *UserRepo) positionsChanged(tx *sql.Tx, userID int64, positions []models.UserPosition) bool {
	rows, err := tx.Query(`SELECT id, user_id, position_type, status, nationality_type,
        faculty_name, department_name, program_name, stream_name, group_code, group_name
        FROM user_positions WHERE user_id = $1`, userID)
	if err != nil {
		return true
	}
	defer rows.Close()

	var existing []models.UserPosition
	for rows.Next() {
		var p models.UserPosition
		if err := rows.Scan(
			&p.ID, &p.UserID, &p.PositionType, &p.Status, &p.NationalityType,
			&p.FacultyName, &p.DepartmentName, &p.ProgramName,
			&p.StreamName, &p.GroupCode, &p.GroupName,
		); err != nil {
			return true
		}
		existing = append(existing, p)
	}

	if len(existing) != len(positions) {
		return true
	}

	for i := range existing {
		if existing[i].PositionType != positions[i].PositionType ||
			existing[i].Status != positions[i].Status ||
			existing[i].NationalityType != positions[i].NationalityType ||
			existing[i].FacultyName != positions[i].FacultyName ||
			existing[i].DepartmentName != positions[i].DepartmentName ||
			existing[i].ProgramName != positions[i].ProgramName ||
			existing[i].StreamName != positions[i].StreamName ||
			existing[i].GroupCode != positions[i].GroupCode ||
			existing[i].GroupName != positions[i].GroupName {
			return true
		}
	}

	return false
}
