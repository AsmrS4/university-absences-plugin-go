package models

type AbsenceReportRow struct {
	ID              int64  `db:"id"`
	StudentID       int64  `db:"student_id"`
	StudentFullName string `db:"student_full_name"`
	GroupCode       string `db:"group_code"`
	GroupName       string `db:"group_name"`
	FacultyName     string `db:"faculty_name"`
	ProgramName     string `db:"program_name"`
	Type            string `db:"application_type"`
	DateFrom        string `db:"date_from"`
	DateTo          string `db:"date_to"`
	Days            int    `db:"days"`
	Status          string `db:"application_status"`
	RejectionReason string `db:"rejection_reason"`
	Comment         string `db:"comment"`
	CreateTime      string `db:"create_time"`
}

type AbsenceReportFilter struct {
	DateFrom    string
	DateTo      string
	StudentName string
	GroupCode   string
	Type        string
	Status      string
}
