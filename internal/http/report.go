package http

import (
	"absence-plugin/internal/enums"
	"absence-plugin/internal/exceptions"
	"absence-plugin/internal/models"
	"absence-plugin/internal/utils"
	"fmt"

	"time"

	wasmplugin "github.com/SuperBotForge/sdk/go-sdk"
)

const xlsxMime = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

func (c *AbsenceController) ExportAbsenceReport(ctx *wasmplugin.EventContext) {
	filter := models.AbsenceReportFilter{
		DateFrom:  ctx.HTTP.Query["date_from"],
		DateTo:    ctx.HTTP.Query["date_to"],
		StudentID: ctx.HTTP.Query["student_id"],
		Type:      ctx.HTTP.Query["type"],
		Status:    ctx.HTTP.Query["status"],
	}

	if filter.Type != "" {
		if err := enums.ValidateAbsenceType(filter.Type); err != nil {
			c.replyBadRequest(ctx, err)
			return
		}
	}
	if filter.Status != "" {
		if err := enums.ValidateStatus(filter.Status); err != nil {
			c.replyBadRequest(ctx, err)
			return
		}
	}
	if err := utils.ValidateReportParams(filter); err != nil {
		c.replyBadRequest(ctx, err)
		return
	}

	rows, err := c.absenceRepo.FindAbsenceReportRows(filter)
	if err != nil {
		ctx.LogError(fmt.Sprintf("find absence report rows: %+v", err))
		c.replyServerError(ctx, err)
		return
	}

	data, err := utils.BuildAbsenceReportXLSX(rows, filter)
	if err != nil {
		ctx.LogError(fmt.Sprintf("build xlsx: %+v", err))
		c.replyServerError(ctx, err)
		return
	}

	filename := fmt.Sprintf("absence_report_%s.xlsx", time.Now().Format("20060102_150405"))

	stored, err := ctx.FileStore(filename, xlsxMime, "document", data)
	if err != nil {
		exceptions.LogError(ctx, err)
	}

	url, err := ctx.FileURL(stored.ID)
	if err != nil {
		exceptions.LogError(ctx, err)
	}

	ctx.JSON(200, map[string]string{
		"url": url,
	})
}
