package utils

import (
	"absence-plugin/internal/models"
	"fmt"
	"strings"
	"time"
)

func CompareDates(dateFrom string, dateTo string) (bool, error) {
	layout := "02.01.2006"

	dateFromFormatted, err := time.Parse(layout, dateFrom)
	if err != nil {
		return false, err
	}
	dateToFormatted, err := time.Parse(layout, dateTo)
	if err != nil {
		return false, err
	}

	return !dateFromFormatted.After(dateToFormatted), nil
}

func IsDateFormatValid(strDate string) bool {
	layout := "02.01.2006"
	_, err := time.Parse(layout, strDate)
	return err == nil
}

func ConvertDate(input string) (string, error) {
	parts := strings.Split(input, ".")
	if len(parts) != 3 {
		return "", fmt.Errorf("invalid date format: %s", input)
	}
	return parts[2] + "-" + parts[1] + "-" + parts[0], nil
}

func FormatDateRange(dateFrom, dateTo string) (string, error) {
	from, err := parseDate(dateFrom)
	if err != nil {
		return "-", err
	}
	to, err := parseDate(dateTo)
	if err != nil {
		return "-", err
	}

	if from.Equal(to) {
		return formatSingleDate(from), nil
	}
	return formatSingleDate(from) + " - " + formatSingleDate(to), nil
}

func FormatDisplayDate(s string) string {
	if s == "" {
		return ""
	}

	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t, err = time.Parse("2006-01-02T15:04:05", s)
		if err != nil {
			return s
		}
	}

	return t.Format("02.01.2006")
}

func IsAbsenceExpired(absence *models.Absence) bool {
	if absence == nil || absence.DateTo == "" {
		return true
	}

	dateTo, err := time.Parse(time.RFC3339, absence.DateTo)
	if err != nil {
		return true
	}

	today := time.Now().Truncate(24 * time.Hour)
	return dateTo.Truncate(24 * time.Hour).Before(today)
}

func parseDate(s string) (time.Time, error) {
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05.0000Z",
		"2006-01-02T15:04:05",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("cannot parse date: %s", s)
}

func formatSingleDate(t time.Time) string {
	months := [...]string{
		"янв", "фев", "мар", "апр", "май", "июн",
		"июл", "авг", "сен", "окт", "ноя", "дек",
	}
	return fmt.Sprintf("%d %s %d", t.Day(), months[t.Month()-1], t.Year())
}
