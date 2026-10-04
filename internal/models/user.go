package models

type User struct {
	ID            int64  `db:"id" json:"id"`
	FullName      string `db:"full_name" json:"full_name"`
	ExternalID    string `db:"external_id" json:"external_id"`
	TsuAccountsID string `db:"tsu_accounts_id" json:"tsu_accounts_id"`
	TsuLinked     bool   `db:"tsu_linked" json:"tsu_linked"`
	IsTeacher     bool   `db:"is_teacher" json:"is_teacher"`
	IsStudent     bool   `db:"is_student" json:"is_student"`
	IsDeanOffice  bool   `db:"is_dean_office" json:"is_dean_office"`
	UpdatedAt     string `db:"updated_at" json:"updated_at"`
}

type UserPosition struct {
	ID              int64  `db:"id" json:"id"`
	UserID          int64  `db:"user_id" json:"user_id"`
	PositionType    string `db:"position_type" json:"position_type"`
	Status          string `db:"status" json:"status"`
	NationalityType string `db:"nationality_type" json:"nationality_type"`
	FacultyName     string `db:"faculty_name" json:"faculty_name"`
	DepartmentName  string `db:"department_name" json:"department_name"`
	ProgramName     string `db:"program_name" json:"program_name"`
	StreamName      string `db:"stream_name" json:"stream_name"`
	GroupCode       string `db:"group_code" json:"group_code"`
	GroupName       string `db:"group_name" json:"group_name"`
}

type StudentDetails struct {
	StudentID       int64  `json:"user_id"`
	Status          string `db:"status" json:"status"`
	FacultyName     string `db:"faculty_name" json:"faculty_name"`
	PositionType    string `db:"position_type" json:"position_type"`
	NationalityType string `db:"nationality_type" json:"nationality_type"`
	GroupCode       string `db:"group_code" json:"group_code"`
}

type UserShort struct {
	UserID   int64  `json:"user_id"`
	FullName string `json:"full_name"`
}
