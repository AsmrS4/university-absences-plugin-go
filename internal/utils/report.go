package utils

import (
	"absence-plugin/internal/models"
	"fmt"
	"time"
)

const reportDateLayout = "2006-01-02"

func ValidateReportParams(filter models.AbsenceReportFilter) error {
	dateFrom, err := parseOptionalDate(filter.DateFrom)
	if err != nil {
		return fmt.Errorf("Неверный параметр date_from")
	}

	dateTo, err := parseOptionalDate(filter.DateTo)
	if err != nil {
		return fmt.Errorf("Неверный параметр date_to")
	}

	if dateFrom != nil && dateTo != nil && dateFrom.After(*dateTo) {
		return fmt.Errorf("Параметр date_from (%s) не должен быть позднее чем date_to (%s)",
			filter.DateFrom, filter.DateTo)
	}

	return nil
}

func parseOptionalDate(s string) (*time.Time, error) {
	if s == "" {
		return nil, nil
	}
	t, err := time.Parse(reportDateLayout, s)
	if err != nil {
		return nil, err
	}
	return &t, nil
}
