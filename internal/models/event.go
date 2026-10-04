package models

type AbsenceStatusEvent struct {
	UserID        int64
	AbsenceID     int64
	AbsenceStatus string
	Reason        string
	MessageKey    string
	Locale        string
}
