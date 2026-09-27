package http

import (
	"absence-plugin/internal/constants"
	"absence-plugin/internal/enums"
	"absence-plugin/internal/models"
	"absence-plugin/internal/persistence"
	"absence-plugin/internal/utils"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	wasmplugin "github.com/SuperBotForge/sdk/go-sdk"
)

type AbsenceController struct {
	userRepo       *persistence.UserRepo
	absenceRepo    *persistence.AbsenceRepo
	userController *UserController
}

func NewAbsenceController(userRepo *persistence.UserRepo, absenceRepo *persistence.AbsenceRepo, userController *UserController) *AbsenceController {
	return &AbsenceController{userRepo: userRepo, absenceRepo: absenceRepo, userController: userController}
}

func (c *AbsenceController) GetAbsenceRequests(ctx *wasmplugin.EventContext) {
	auth := c.userController.СheckAuthorization(ctx)
	if !auth {
		return
	}

	params := models.FilterParams{
		FullName:  ctx.HTTP.Query["full_name"],
		GroupCode: ctx.HTTP.Query["group_code"],
		Type:      ctx.HTTP.Query["type"],
		Page:      0,
		Size:      20,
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
		return
	}

	absences, total, err := c.absenceRepo.FindAbsenceByParams(params)
	if err != nil {
		c.replyServerError(ctx, err)
		return
	}
	if len(absences) == 0 {
		c.fallbackResult(ctx)
		return
	}

	count := 0
	if pagination["size"] > 0 {
		count = int(total) / int(pagination["size"])
		if int(total)%int(pagination["size"]) != 0 {
			count++
		}
	}

	ctx.JSON(200, models.AbsenceRequests{
		Data:  absences,
		Total: int(total),
		Count: count,
		Size:  pagination["size"],
		Page:  pagination["page"] + 1,
	})
}

func (c *AbsenceController) GetAbsenceToExtend(ctx *wasmplugin.EventContext) {
	auth := c.userController.СheckAuthorization(ctx)
	if !auth {
		return
	}

	params := models.FilterParams{
		FullName:  ctx.HTTP.Query["full_name"],
		GroupCode: ctx.HTTP.Query["group_code"],
		Type:      ctx.HTTP.Query["type"],
		Page:      0,
		Size:      20,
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
		return
	}

	absences, total, err := c.absenceRepo.FindAbsenceToExtend(params)
	if err != nil {
		c.replyServerError(ctx, err)
		return
	}
	if len(absences) == 0 {
		c.fallbackResult(ctx)
		return
	}

	count := 0
	if pagination["size"] > 0 {
		count = int(total) / int(pagination["size"])
		if int(total)%int(pagination["size"]) != 0 {
			count++
		}
	}

	ctx.JSON(200, models.AbsenceRequests{
		Data:  absences,
		Total: int(total),
		Count: count,
		Size:  pagination["size"],
		Page:  pagination["page"] + 1,
	})

}

func (c *AbsenceController) GetAbsenceHistoryRequests(ctx *wasmplugin.EventContext) {
	auth := c.userController.СheckAuthorization(ctx)
	if !auth {
		return
	}

	params := models.HistoryParams{
		FullName:  ctx.HTTP.Query["full_name"],
		GroupCode: ctx.HTTP.Query["group_code"],
		DateFrom:  ctx.HTTP.Query["date_from"],
		DateTo:    ctx.HTTP.Query["date_to"],
		Type:      ctx.HTTP.Query["type"],
		Page:      0,
		Size:      20,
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
		return
	}

	absences, total, err := c.absenceRepo.FindAbsenceHistoryByParams(params)
	if err != nil {
		c.replyServerError(ctx, err)
		return
	}
	if len(absences) == 0 {
		c.fallbackResult(ctx)
		return
	}

	count := 0
	if pagination["size"] > 0 {
		count = int(total) / int(pagination["size"])
		if int(total)%int(pagination["size"]) != 0 {
			count++
		}
	}

	ctx.JSON(200, models.AbsenceRequests{
		Data:  absences,
		Total: int(total),
		Count: count,
		Size:  pagination["size"],
		Page:  pagination["page"] + 1,
	})
}

func (c *AbsenceController) GetAbsenceDetails(ctx *wasmplugin.EventContext) {
	auth := c.userController.СheckAuthorization(ctx)
	if !auth {
		return
	}

	id := c.validateId(ctx)
	if id == 0 {
		return
	}

	absence, err := c.absenceRepo.FindByID(id)
	if err != nil {
		c.replyNotFound(ctx)
		return
	}

	if absence == nil {
		c.replyNotFound(ctx)
		return
	}

	ctx.JSON(200, absence)
}

func (c *AbsenceController) GetAbsenceAttachments(ctx *wasmplugin.EventContext) {
	auth := c.userController.СheckAuthorization(ctx)
	if !auth {
		return
	}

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

	for idx, file := range attachments {
		url, err := ctx.FileURL(file.FileID)
		if err != nil {
			attachments[idx].StorageURL = ""
			continue
		}
		attachments[idx].StorageURL = url
	}

	ctx.JSON(200, attachments)

}

func (c *AbsenceController) Approve(ctx *wasmplugin.EventContext) {
	auth := c.userController.СheckAuthorization(ctx)
	if !auth {
		return
	}

	id := c.validateId(ctx)
	if id == 0 {
		return
	}

	student_id, err := c.absenceRepo.Approve(id)
	if err != nil {
		c.replyBadRequest(ctx, fmt.Errorf("request process failed."))
		return
	}

	event := &models.AbsenceStatusEvent{
		UserID:        student_id,
		AbsenceID:     id,
		AbsenceStatus: string(enums.Approved),
		Reason:        "",
		MessageKey:    constants.Done,
		Locale:        "ru",
	}

	err = wasmplugin.PublishEvent("absence.change", event)
	if err != nil {
		ctx.LogError(fmt.Sprintf("failed send notification after rejection: %s", err.Error()))
	}

	ctx.JSON(200, true)
}

func (c *AbsenceController) Reject(ctx *wasmplugin.EventContext) {
	auth := c.userController.СheckAuthorization(ctx)
	if !auth {
		return
	}

	id := c.validateId(ctx)
	if id == 0 {
		return
	}

	var payload struct {
		Reason string `json:"reason"`
	}
	if err := json.Unmarshal([]byte(ctx.HTTP.Body), &payload); err != nil {
		ctx.JSON(400, map[string]string{"error": "invalid JSON body"})
		return
	}

	reason := strings.TrimSpace(payload.Reason)
	if reason == "" {
		ctx.JSON(400, map[string]string{"error": "rejection reason is required"})
		return
	}

	student_id, reason, err := c.absenceRepo.Reject(id, reason)
	if err != nil {
		c.replyBadRequest(ctx, fmt.Errorf("request process failed."))
		return
	}

	event := &models.AbsenceStatusEvent{
		UserID:        student_id,
		AbsenceID:     id,
		AbsenceStatus: string(enums.Rejected),
		Reason:        reason,
		MessageKey:    constants.Rejected,
		Locale:        "ru",
	}

	err = wasmplugin.PublishEvent("absence.change", event)
	if err != nil {
		ctx.LogError(fmt.Sprintf("failed send notification after rejection: %s", err.Error()))
	}

	ctx.JSON(200, true)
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
	ctx.JSON(404, map[string]string{
		"error": "entity not found",
	})
}

func (c *AbsenceController) fallbackResult(ctx *wasmplugin.EventContext) {
	absences := make([]*models.AbsenceJSON, 0)
	ctx.JSON(200, models.AbsenceRequests{
		Data:  absences,
		Total: 0,
		Page:  0,
		Size:  0,
	})
}

func (c *AbsenceController) validateId(ctx *wasmplugin.EventContext) int64 {
	strId := ctx.HTTP.Query["absence_id"]
	if strId == "" {
		c.replyBadRequest(ctx, fmt.Errorf("absence id is required"))
		return 0
	}

	id, err := strconv.ParseInt(strId, 10, 64)
	if err != nil {
		c.replyBadRequest(ctx, fmt.Errorf("invalid ID format: int is required."))
		return 0
	}
	return id
}
