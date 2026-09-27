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

func IsStatusValid(status string) bool {
	err := ValidateStatus(status)
	return err == nil
}

func IsAbsenceTypeValid(absenceType string) bool {
	err := ValidateAbsenceType(absenceType)
	return err == nil
}

func ValidateAbsenceType(absenceType string) error {
	if absenceType == "" {
		return nil
	}
	switch AbsenceType(absenceType) {
	case Medical, Sick, BusinessTrip, Study, Another:
		return nil
	default:
		return fmt.Errorf("invalid absence type: %q", absenceType)
	}
}

type EnumOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

func StatusOptions() []EnumOption {
	return []EnumOption{
		{Value: string(Pending), Label: "На рассмотрении"},
		{Value: string(Approved), Label: "Одобрено"},
		{Value: string(Recalled), Label: "Отозвано"},
		{Value: string(Rejected), Label: "Отклонено"},
	}
}

func TypeOptions() []EnumOption {
	return []EnumOption{
		{Value: string(Medical), Label: "Медицинский"},
		{Value: string(Sick), Label: "Болезнь"},
		{Value: string(BusinessTrip), Label: "Командировка"},
		{Value: string(Study), Label: "Учёба"},
		{Value: string(Another), Label: "Другое"},
	}
}
