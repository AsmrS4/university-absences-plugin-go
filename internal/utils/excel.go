package utils

import (
	"absence-plugin/internal/models"
	"fmt"
	"time"

	"github.com/xuri/excelize/v2"
)

func BuildAbsenceReportXLSX(rows []*models.AbsenceReportRow, filter models.AbsenceReportFilter) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	const sheet = "Отчёт"
	f.SetSheetName("Sheet1", sheet)

	titleStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 14},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})

	metaStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 10, Color: "666666"},
		Alignment: &excelize.Alignment{Horizontal: "left"},
	})

	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "FFFFFF", Size: 11},
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"305496"}},
		Alignment: &excelize.Alignment{
			Horizontal: "center", Vertical: "center", WrapText: true,
		},
		Border: []excelize.Border{
			{Type: "left", Color: "FFFFFF", Style: 1},
			{Type: "right", Color: "FFFFFF", Style: 1},
			{Type: "top", Color: "FFFFFF", Style: 1},
			{Type: "bottom", Color: "FFFFFF", Style: 1},
		},
	})

	cellStyle, _ := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{Vertical: "center", WrapText: true},
		Border: []excelize.Border{
			{Type: "left", Color: "D9D9D9", Style: 1},
			{Type: "right", Color: "D9D9D9", Style: 1},
			{Type: "top", Color: "D9D9D9", Style: 1},
			{Type: "bottom", Color: "D9D9D9", Style: 1},
		},
	})

	approvedStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Color: "1F7A1F", Bold: true},
		Alignment: &excelize.Alignment{Vertical: "center", Horizontal: "center"},
		Border: []excelize.Border{
			{Type: "left", Color: "D9D9D9", Style: 1},
			{Type: "right", Color: "D9D9D9", Style: 1},
			{Type: "top", Color: "D9D9D9", Style: 1},
			{Type: "bottom", Color: "D9D9D9", Style: 1},
		},
	})

	rejectedStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Color: "C00000", Bold: true},
		Alignment: &excelize.Alignment{Vertical: "center", Horizontal: "center"},
		Border: []excelize.Border{
			{Type: "left", Color: "D9D9D9", Style: 1},
			{Type: "right", Color: "D9D9D9", Style: 1},
			{Type: "top", Color: "D9D9D9", Style: 1},
			{Type: "bottom", Color: "D9D9D9", Style: 1},
		},
	})

	pendingStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Color: "B26B00", Bold: true},
		Alignment: &excelize.Alignment{Vertical: "center", Horizontal: "center"},
		Border: []excelize.Border{
			{Type: "left", Color: "D9D9D9", Style: 1},
			{Type: "right", Color: "D9D9D9", Style: 1},
			{Type: "top", Color: "D9D9D9", Style: 1},
			{Type: "bottom", Color: "D9D9D9", Style: 1},
		},
	})

	f.SetCellValue(sheet, "A1", "Отчёт по заявкам на отсутствие")
	f.SetCellStyle(sheet, "A1", "A1", titleStyle)
	f.MergeCell(sheet, "A1", "L1")
	f.SetRowHeight(sheet, 1, 24)

	meta := fmt.Sprintf("Сформирован: %s", time.Now().Format("02.01.2006 15:04"))
	if filter.DateFrom != "" || filter.DateTo != "" {
		meta += fmt.Sprintf("   |   Период: %s — %s", filter.DateFrom, filter.DateTo)
	}
	if filter.GroupCode != "" {
		meta += "   |   Группа: " + filter.GroupCode
	}
	if filter.Type != "" {
		meta += "   |   Тип: " + filter.Type
	}
	if filter.Status != "" {
		meta += "   |   Статус: " + filter.Status
	}
	f.SetCellValue(sheet, "A2", meta)
	f.SetCellStyle(sheet, "A2", "A2", metaStyle)
	f.MergeCell(sheet, "A2", "L2")

	f.SetCellValue(sheet, "A3", fmt.Sprintf("Всего записей: %d", len(rows)))
	f.SetCellStyle(sheet, "A3", "A3", metaStyle)
	f.MergeCell(sheet, "A3", "L3")

	headers := []string{
		"№",
		"ФИО студента",
		"Группа",
		"Факультет",
		"Образовательная программа",
		"Тип отсутствия",
		"Дата с",
		"Дата по",
		"Дней",
		"Статус",
		"Причина отказа",
		"Комментарий",
	}
	const headerRow = 5
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, headerRow)
		f.SetCellValue(sheet, cell, h)
	}
	f.SetCellStyle(sheet, "A5", "L5", headerStyle)
	f.SetRowHeight(sheet, headerRow, 28)

	var trStatus string

	for i, row := range rows {
		r := headerRow + 1 + i
		if row.Status == "approved" {
			trStatus = "Одобрен"
		} else if row.Status == "rejected" {
			trStatus = "Отклонен"
		}
		f.SetCellValue(sheet, fmt.Sprintf("A%d", r), i+1)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", r), row.StudentFullName)
		f.SetCellValue(sheet, fmt.Sprintf("C%d", r), row.GroupCode)
		f.SetCellValue(sheet, fmt.Sprintf("D%d", r), row.FacultyName)
		f.SetCellValue(sheet, fmt.Sprintf("E%d", r), row.ProgramName)
		f.SetCellValue(sheet, fmt.Sprintf("F%d", r), row.Type)
		f.SetCellValue(sheet, fmt.Sprintf("G%d", r), FormatDisplayDate(row.DateFrom))
		f.SetCellValue(sheet, fmt.Sprintf("H%d", r), FormatDisplayDate(row.DateTo))
		f.SetCellValue(sheet, fmt.Sprintf("I%d", r), row.Days)
		f.SetCellValue(sheet, fmt.Sprintf("J%d", r), trStatus)
		f.SetCellValue(sheet, fmt.Sprintf("K%d", r), row.RejectionReason)
		f.SetCellValue(sheet, fmt.Sprintf("L%d", r), row.Comment)

		f.SetCellStyle(sheet, fmt.Sprintf("A%d", r), fmt.Sprintf("L%d", r), cellStyle)

		var statusStyle int
		switch row.Status {
		case "approved":
			statusStyle = approvedStyle
		case "rejected":
			statusStyle = rejectedStyle
		case "pending":
			statusStyle = pendingStyle
		}
		if statusStyle != 0 {
			f.SetCellStyle(sheet, fmt.Sprintf("J%d", r), fmt.Sprintf("J%d", r), statusStyle)
		}
	}

	lastRow := headerRow + len(rows)

	_ = f.AutoFilter(sheet, fmt.Sprintf("A%d:L%d", headerRow, lastRow), nil)

	_ = f.SetPanes(sheet, &excelize.Panes{
		Freeze:      true,
		YSplit:      headerRow,
		TopLeftCell: fmt.Sprintf("A%d", headerRow+1),
		ActivePane:  "bottomLeft",
	})

	widths := map[string]float64{
		"A": 5, "B": 30, "C": 14, "D": 28, "E": 32,
		"F": 16, "G": 12, "H": 12, "I": 8, "J": 12,
		"K": 30, "L": 30,
	}
	for col, w := range widths {
		f.SetColWidth(sheet, col, col, w)
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("write xlsx to buffer: %w", err)
	}
	return buf.Bytes(), nil
}
