package enums

type AbsenceStatus string

const (
	Pending  AbsenceStatus = "pending"
	Approved AbsenceStatus = "approved"
	Recalled AbsenceStatus = "recalled"
	Rejected AbsenceStatus = "rejected"
)
