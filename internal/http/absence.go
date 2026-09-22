package http

import (
	"absence-plugin/internal/enums"
	"absence-plugin/internal/models"
	"absence-plugin/internal/persistence"
	"absence-plugin/internal/utils"
	"fmt"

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

}

func (c *AbsenceController) GetAbsenceAttachments(ctx *wasmplugin.EventContext) {

}

func (c *AbsenceController) Approve(ctx *wasmplugin.EventContext) {

}

func (c *AbsenceController) Reject(ctx *wasmplugin.EventContext) {

}

func (c *AbsenceController) GetReport(ctx *wasmplugin.EventContext) {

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

func (c *AbsenceController) fallbackResult(ctx *wasmplugin.EventContext) {
	ctx.JSON(200, models.AbsenceRequests{
		Data:  nil,
		Total: 0,
		Page:  0,
		Size:  0,
	})
}
