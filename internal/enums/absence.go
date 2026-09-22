package enums

import "fmt"

type AbsenceStatus string
type AbsenceType string

const (
	Pending  AbsenceStatus = "pending"
	Approved AbsenceStatus = "approved"
	Recalled AbsenceStatus = "recalled"
	Rejected AbsenceStatus = "rejected"
)

const (
	Medical      AbsenceType = "medical"
	Sick         AbsenceType = "sick"
	BusinessTrip AbsenceType = "business_trip"
	Study        AbsenceType = "study"
	Another      AbsenceType = "another"
)

func ValidateStatus(absenceStatus string) error {
	switch AbsenceStatus(absenceStatus) {
	case Pending, Approved, Recalled, Rejected:
		return nil
	default:
		return fmt.Errorf("invalid absence status: %q", absenceStatus)
	}
}

func ValidateAbsenceType(absenceType string) error {
	switch AbsenceType(absenceType) {
	case Medical, Sick, BusinessTrip, Study, Another:
		return nil
	default:
		return fmt.Errorf("invalid absence type: %q", absenceType)
	}
}
