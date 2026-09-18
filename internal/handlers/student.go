package handlers

import (
	"absence-plugin/internal/models"
	"absence-plugin/internal/usecases"
	"absence-plugin/internal/utils"
	"fmt"

	wasmplugin "github.com/SuperBotForge/sdk/go-sdk"
)

type StudentHandler struct {
	cat      *wasmplugin.Catalog
	service  *usecases.StudentUseCases
	registry map[string]utils.AbsencesTypeConfig
}

func NewStudentHandler(cat *wasmplugin.Catalog, service *usecases.StudentUseCases, registry map[string]utils.AbsencesTypeConfig) *StudentHandler {
	return &StudentHandler{cat: cat, service: service, registry: registry}
}

func (h *StudentHandler) CreateAbsenceRequest(ctx *wasmplugin.EventContext) error {
	tr := h.cat.Tr(ctx.Locale())
	absence := ctx.Param("absence_type")
	studentID := ctx.Messenger.UserID

	h.service.SaveOrUpdateStudent(ctx)

	if absence == "" {
		ctx.Reply(wasmplugin.NewMessage(tr("absence_type_required")))
		return nil
	}

	abs, ok := h.registry[absence]
	if ok && abs.RequiresAttachments && !ctx.HasFiles() {
		tr := h.cat.Tr(ctx.Locale())
		ctx.Reply(wasmplugin.NewMessage(tr("attachments_required")))
		return nil
	}

	prefix := absence + "_"

	dateFrom := ctx.Param(prefix + "date_from")
	dateTo := ctx.Param(prefix + "date_to")

	if dateFrom == "" && dateTo == "" {
		singleDate := ctx.Param(prefix + "date")
		if singleDate != "" {
			dateFrom = singleDate
			dateTo = singleDate
		}
	}

	var files []*models.File
	if ctx.HasFiles() {
		for _, f := range ctx.Files() {
			data, err := ctx.FileReadAll(f.ID)
			if err != nil {
				ctx.LogError(fmt.Sprintf("failed to read file %s: %v", f.Name, err))
				continue
			}
			stored, err := ctx.FileStore(f.Name, f.MIMEType, f.FileType, data)
			if err != nil {
				ctx.LogError(fmt.Sprintf("failed to store file %s: %v", f.Name, err))
				continue
			}
			files = append(files, &models.File{
				ID:       stored.ID,
				Name:     stored.Name,
				MIMEType: stored.MIMEType,
				FileType: stored.FileType,
			})
		}
	}

	id, err := h.service.SaveAbsenceRequest(ctx, models.CreateAbsenceRequest{
		StudentID:   studentID,
		AbsenceType: absence,
		DateFrom:    dateFrom,
		DateTo:      dateTo,
		Comment:     ctx.Param(prefix + "comment"),
		Files:       files,
	})

	if err != nil {
		ctx.LogError(fmt.Sprintf("failed to save absence request: %v", err))
		ctx.Reply(wasmplugin.NewLocalizedMessage(h.cat.L("error_default")))
		return nil
	}

	ctx.Reply(wasmplugin.NewMessage(fmt.Sprintf(tr("absence_created"), id)))
	ctx.Log(fmt.Sprintf("absence request %d created by user %d", id, studentID))
	return nil
}

func (h *StudentHandler) RecallAbsenceRequest(ctx *wasmplugin.EventContext) error {
	return nil
}

func (h *StudentHandler) EditAbsenceRequest(ctx *wasmplugin.EventContext) error {
	return nil
}

func (h *StudentHandler) GetAbsenceRequests(ctx *wasmplugin.EventContext) error {
	return nil
}

func (h *StudentHandler) GetApprovedAbsences(ctx *wasmplugin.EventContext) error {
	return nil
}

func (h *StudentHandler) GetDetails(ctx *wasmplugin.EventContext) error {
	return nil
}

func (h *StudentHandler) ExtendAbsence(ctx *wasmplugin.EventContext) error {
	return nil
}
