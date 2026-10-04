package models

import (
	"absence-plugin/internal/enums"
)

type Absence struct {
	ID              int64               `db:"id" json:"id"`
	StudentID       int64               `db:"student_id" json:"student_id"`
	Type            string              `db:"application_type" json:"application_type"`
	DateFrom        string              `db:"date_from" json:"date_from"`
	DateTo          string              `db:"date_to" json:"date_to"`
	RelatedTo       int64               `db:"related_to" json:"related_to"`
	Status          enums.AbsenceStatus `db:"application_status" json:"application_status"`
	Comment         string              `db:"comment" json:"comment"`
	RejectionReason string              `db:"rejection_reason" json:"rejection_reason"`
	CreateTime      string              `db:"create_time" json:"create_time"`
}

type AbsenceAttachment struct {
	ID            int64  `db:"id" json:"id"`
	ApplicationID int64  `db:"application_id" json:"application_id"`
	FileID        string `db:"file_id" json:"file_id"`
	FileName      string `db:"file_name" json:"file_name"`
	MIMEType      string `db:"mime_type" json:"mime_type"`
	FileType      string `db:"file_type" json:"file_type"`
	StorageURL    string `db:"storage_url" json:"storage_url"`
	UploadedAt    string `db:"uploaded_at" json:"uploaded_at"`
}

type AbsenceJSON struct {
	ID              int64               `json:"id"`
	StudentID       int64               `json:"student_id"`
	StudentFullname string              `json:"student_fullname"`
	Type            string              `json:"application_type"`
	DateFrom        string              `json:"date_from"`
	DateTo          string              `json:"date_to"`
	RelatedTo       int64               `json:"related_to"`
	Status          enums.AbsenceStatus `json:"application_status"`
	Comment         string              `json:"comment"`
	RejectionReason string              `json:"rejection_reason"`
	CreateTime      string              `json:"create_time"`
}

type AbsenceType struct {
	ID             string
	Name           string
	MaxAttachments int
}

type CreateAbsenceRequest struct {
	StudentID   int64
	AbsenceType string
	DateFrom    string
	DateTo      string
	RelatedTo   int64
	Comment     string
	Files       []*File
}

type File struct {
	ID       string `json:"file_id"`
	Name     string `json:"file_name"`
	MIMEType string `json:"file_type"`
	FileType string `json:"mime_type"`
}

type AbsenceRequests struct {
	Data  []*AbsenceJSON `json:"data"`
	Total int            `json:"total"`
	Count int            `json:"count"`
	Page  int            `json:"page"`
	Size  int            `json:"size"`
}
