package http

import (
	"absence-plugin/internal/enums"
	"absence-plugin/internal/models"
	"absence-plugin/internal/persistence"
	"absence-plugin/internal/utils"
	"database/sql"
	"errors"
	"fmt"
	"strconv"

	wasmplugin "github.com/SuperBotForge/sdk/go-sdk"
)

type AbsenceController struct {
	userRepo    *persistence.UserRepo
	absenceRepo *persistence.AbsenceRepo
}

func NewAbsenceController(userRepo *persistence.UserRepo, absenceRepo *persistence.AbsenceRepo) *AbsenceController {
	return &AbsenceController{userRepo: userRepo, absenceRepo: absenceRepo}
}

func (c *AbsenceController) GetAbsenceRequests(ctx *wasmplugin.EventContext) {
	params := models.FilterParams{
		FullName:  ctx.HTTP.Query["full_name"],
		GroupCode: ctx.HTTP.Query["group_code"],
		Type:      ctx.HTTP.Query["type"],
		Status:    ctx.HTTP.Query["status"],
		Page:      0,
		Size:      10,
	}

	pagination, err := utils.GetValidatedParams(ctx.HTTP)
	if err != nil {
		ctx.LogError(fmt.Sprintf("pagination parsing error: %+v", err))
	}
	if pagination != nil {
		params.Size = pagination["size"]
		params.Page = pagination["page"]
	}

	err = enums.ValidateAbsenceType(params.Type)
	if err != nil {
		c.replyBadRequest(ctx, err)
	}

	err = enums.ValidateStatus(params.Status)
	if err != nil {
		c.replyBadRequest(ctx, err)
	}

	absences, err := c.absenceRepo.FindAbsenceByParams(params)
	if err != nil {
		c.replyServerError(ctx, err)
		return
	}
	if len(absences) == 0 {
		c.fallbackResult(ctx)
		return
	}

	ctx.JSON(200, models.AbsenceRequests{
		Data:  absences,
		Total: len(absences),
		Size:  pagination["size"],
		Page:  pagination["page"],
	})
}

func (c *AbsenceController) GetAbsenceForeignRequests(ctx *wasmplugin.EventContext) {
	params := models.FilterParams{
		FullName:  ctx.HTTP.Query["full_name"],
		GroupCode: ctx.HTTP.Query["group_code"],
		Type:      ctx.HTTP.Query["type"],
		Status:    ctx.HTTP.Query["status"],
		Page:      0,
		Size:      10,
	}

	pagination, err := utils.GetValidatedParams(ctx.HTTP)
	if err != nil {
		ctx.LogError(fmt.Sprintf("pagination parsing error: %+v", err))
	}
	if pagination != nil {
		params.Size = pagination["size"]
		params.Page = pagination["size"]
	}

	err = enums.ValidateAbsenceType(params.Type)
	if err != nil {
		c.replyBadRequest(ctx, err)
	}

	err = enums.ValidateStatus(params.Status)
	if err != nil {
		c.replyBadRequest(ctx, err)
	}

	absences, err := c.absenceRepo.FindForeignAbsenceByParams(params)
	if err != nil {
		c.replyServerError(ctx, err)
		return
	}
	if len(absences) == 0 {
		c.fallbackResult(ctx)
		return
	}

	ctx.JSON(200, models.AbsenceRequests{
		Data:  absences,
		Total: len(absences),
		Size:  pagination["size"],
		Page:  pagination["page"],
	})
}

func (c *AbsenceController) GetAbsenceHistoryRequests(ctx *wasmplugin.EventContext) {
	params := models.FilterParams{
		FullName:  ctx.HTTP.Query["full_name"],
		GroupCode: ctx.HTTP.Query["group_code"],
		Type:      ctx.HTTP.Query["type"],
		Status:    ctx.HTTP.Query["status"],
		Page:      0,
		Size:      10,
	}

	pagination, err := utils.GetValidatedParams(ctx.HTTP)
	if err != nil {
		ctx.LogError(fmt.Sprintf("pagination parsing error: %+v", err))
	}
	if pagination != nil {
		params.Size = pagination["size"]
		params.Page = pagination["size"]
	}

	err = enums.ValidateAbsenceType(params.Type)
	if err != nil {
		c.replyBadRequest(ctx, err)
	}

	err = enums.ValidateStatus(params.Status)
	if err != nil {
		c.replyBadRequest(ctx, err)
	}

	absences, err := c.absenceRepo.FindAbsenceHistoryByParams(params)
	if err != nil {
		c.replyServerError(ctx, err)
		return
	}
	if len(absences) == 0 {
		c.fallbackResult(ctx)
		return
	}

	ctx.JSON(200, models.AbsenceRequests{
		Data:  absences,
		Total: len(absences),
		Size:  pagination["size"],
		Page:  pagination["page"],
	})
}

func (c *AbsenceController) GetAbsenceDetails(ctx *wasmplugin.EventContext) {
	id := c.validateId(ctx)
	if id == 0 {
		return
	}

	absence, err := c.absenceRepo.FindByID(id)
	if err != nil {
		c.replyNotFound(ctx)
	}

	ctx.JSON(200, absence)
}

func (c *AbsenceController) GetAbsenceAttachments(ctx *wasmplugin.EventContext) {
	id := c.validateId(ctx)
	if id == 0 {
		return
	}

	attachments, err := c.absenceRepo.FindAbsenceAttachments(id)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			c.replyServerError(ctx, err)
		}
		return
	}

	ctx.JSON(200, attachments)

}

func (c *AbsenceController) Approve(ctx *wasmplugin.EventContext) {
	id := c.validateId(ctx)
	if id == 0 {
		return
	}

	err := c.absenceRepo.Approve(id)
	if err != nil {
		c.replyBadRequest(ctx, fmt.Errorf("Request process failed."))
	}
	return
}

func (c *AbsenceController) Reject(ctx *wasmplugin.EventContext) {
	id := c.validateId(ctx)
	if id == 0 {
		return
	}

	err := c.absenceRepo.Reject(id)
	if err != nil {
		c.replyBadRequest(ctx, fmt.Errorf("Request process failed."))
	}
	return
}

func (c *AbsenceController) GetReport(ctx *wasmplugin.EventContext) {
	//TODO: сделать
}

func (c *AbsenceController) replyServerError(ctx *wasmplugin.EventContext, err error) {
	ctx.LogError(fmt.Sprintf("http server error processing: %+v", err))
	ctx.JSON(500, map[string]string{
		"error": "internal server error",
	})
}

func (c *AbsenceController) replyBadRequest(ctx *wasmplugin.EventContext, err error) {
	ctx.JSON(400, map[string]string{
		"error": err.Error(),
	})
}

func (c *AbsenceController) replyNotFound(ctx *wasmplugin.EventContext) {
	ctx.JSON(401, map[string]string{
		"error": "Entity not found",
	})
}

func (c *AbsenceController) fallbackResult(ctx *wasmplugin.EventContext) {
	ctx.JSON(200, models.AbsenceRequests{
		Data:  nil,
		Total: 0,
		Page:  0,
		Size:  0,
	})
}

func (c *AbsenceController) validateId(ctx *wasmplugin.EventContext) int64 {
	strId := ctx.HTTP.Query["absence_id"]
	if strId == "" {
		c.replyBadRequest(ctx, fmt.Errorf("Absence id is required"))
		return 0
	}

	id, err := strconv.ParseInt(strId, 10, 64)
	if err != nil {
		c.replyBadRequest(ctx, fmt.Errorf("Invalid ID format. Int is required."))
		return 0
	}
	return id
}
