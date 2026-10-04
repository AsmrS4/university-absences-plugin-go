package handlers

import (
	"absence-plugin/internal/exceptions"
	"absence-plugin/internal/models"
	"absence-plugin/internal/usecases"
	"absence-plugin/internal/utils"
	"fmt"
	"strings"

	wasmplugin "github.com/SuperBotForge/sdk/go-sdk"
)

type StudentHandler struct {
	cat             *wasmplugin.Catalog
	studentUseCases *usecases.StudentUseCases
	absenceUseCases *usecases.AbsenceUseCase
	registry        map[string]utils.AbsencesTypeConfig
}

func NewStudentHandler(
	cat *wasmplugin.Catalog,
	studentUseCases *usecases.StudentUseCases,
	absenceUseCases *usecases.AbsenceUseCase,
	registry map[string]utils.AbsencesTypeConfig,
) *StudentHandler {
	return &StudentHandler{
		cat:             cat,
		registry:        registry,
		studentUseCases: studentUseCases,
		absenceUseCases: absenceUseCases,
	}
}

func (h *StudentHandler) CreateAbsenceRequest(ctx *wasmplugin.EventContext) error {
	absence := ctx.Param("absence_type")
	studentID := ctx.Messenger.UserID

	h.studentUseCases.SaveOrUpdateStudent(ctx)

	if absence == "" {
		exceptions.HandleError(ctx, h.cat, "absence_type_required")
		return nil
	}

	abs, ok := h.registry[absence]
	if ok && abs.RequiresAttachments && !ctx.HasFiles() {
		exceptions.HandleError(ctx, h.cat, "absence_type_required")
		return nil
	}

	prefix := absence + "_"

	dateFrom := ctx.Param(prefix + "date_from")
	dateTo := ctx.Param(prefix + "date_to")
	comment := ctx.Param(prefix + "comment")
	comment = strings.TrimSpace(comment)
	if comment == "-" {
		comment = ""
	}

	if dateFrom != "" && dateTo != "" {
		res, err := utils.CompareDates(dateFrom, dateTo)
		if err != nil {
			exceptions.LogError(ctx, err)
		}
		if !res {
			exceptions.HandleError(ctx, h.cat, "invalid_dates")
			return nil
		}
	}

	if dateFrom == "" && dateTo == "" {
		singleDate := ctx.Param(prefix + "date")
		if singleDate != "" {
			dateFrom = singleDate
			dateTo = singleDate
		}
	}

	dateFrom, _ = utils.ConvertDate(dateFrom)
	dateTo, _ = utils.ConvertDate(dateTo)

	files, err := h.processFiles(ctx)
	if err != nil {
		exceptions.HandleError(ctx, h.cat, err.Error())
		return nil
	}

	id, err := h.absenceUseCases.SaveAbsenceRequest(ctx, models.CreateAbsenceRequest{
		StudentID:   studentID,
		AbsenceType: absence,
		DateFrom:    dateFrom,
		RelatedTo:   0,
		DateTo:      dateTo,
		Comment:     comment,
		Files:       files,
	})

	if err != nil {
		exceptions.LogError(ctx, err)
		exceptions.HandleError(ctx, h.cat, "absence_type_required")
		return nil
	}

	h.successfulReply(ctx, "absence_created", id)
	return nil
}

func (h *StudentHandler) GetAbsenceRequests(ctx *wasmplugin.CallbackContext) ([]*models.Absence, error) {
	absences, err := h.absenceUseCases.GetAbsences(ctx)
	if err != nil {
		return nil, err
	}
	return absences, nil
}

func (h *StudentHandler) GetApprovedAbsences(ctx *wasmplugin.CallbackContext) ([]*models.Absence, error) {
	absences, err := h.absenceUseCases.GetApproved(ctx)
	if err != nil {
		return nil, err
	}
	return absences, nil
}

func (h *StudentHandler) GetDetails(ctx *wasmplugin.EventContext) error {
	id, err := utils.ParseMessengerID(ctx, "absence_id")
	if err != nil {
		exceptions.LogError(ctx, err)
		exceptions.HandleError(ctx, h.cat, "incorrect_id")
		return nil
	}

	absence, err := h.absenceUseCases.GetAbsenceDetails(id)
	if err != nil {
		exceptions.LogError(ctx, err)
		exceptions.HandleError(ctx, h.cat, "absence_type_required")
		return nil
	}
	if absence == nil {
		exceptions.HandleError(ctx, h.cat, "absence_not_found")
		return nil
	}

	msg := h.buildMsg(absence, ctx)
	ctx.Reply(wasmplugin.NewMessage(msg))
	return nil
}

func (h *StudentHandler) RecallAbsenceRequest(ctx *wasmplugin.EventContext) error {
	confirm := ctx.Param("confirm_cancellation")
	if confirm != "yes" {
		return nil
	}

	id, err := utils.ParseMessengerID(ctx, "absence_id")
	if err != nil {
		exceptions.LogError(ctx, err)
		exceptions.HandleError(ctx, h.cat, "incorrect_id")
		return nil
	}

	err = h.absenceUseCases.RecallAbsenceRequest(id)
	if err != nil {
		exceptions.LogError(ctx, err)
		exceptions.HandleError(ctx, h.cat, "error_default")
		return nil
	}

	h.successfulReply(ctx, "successful_recalled")
	return nil
}

func (h *StudentHandler) ExtendAbsence(ctx *wasmplugin.EventContext) error {
	comment := ctx.Param("comment")
	dateToParam := ctx.Param("filter_date_to")
	dateTo, _ := utils.ConvertDate(dateToParam)

	id, err := utils.ParseMessengerID(ctx, "absence_id")
	if err != nil {
		exceptions.HandleError(ctx, h.cat, "incorrect_id")
		return nil
	}

	comment = strings.TrimSpace(comment)
	if comment == "-" {
		comment = ""
	}

	absence, _ := h.absenceUseCases.GetAbsenceDetails(id)
	if absence.Status != "approved" {
		exceptions.HandleError(ctx, h.cat, "absence_not_approved")
		return nil
	}

	files, err := h.processFiles(ctx)
	if err != nil {
		exceptions.HandleError(ctx, h.cat, err.Error())
		return nil
	}

	_, err = h.absenceUseCases.SaveAbsenceRequest(ctx, models.CreateAbsenceRequest{
		StudentID:   ctx.Messenger.UserID,
		AbsenceType: absence.Type,
		DateFrom:    absence.DateFrom,
		RelatedTo:   id,
		DateTo:      dateTo,
		Comment:     comment,
		Files:       files,
	})

	if err != nil {
		exceptions.LogError(ctx, err)
		exceptions.HandleError(ctx, h.cat, "error_default")
		return nil
	}

	h.successfulReply(ctx, "extend_created")
	return nil
}

func (h *StudentHandler) buildMsg(absence *models.AbsenceJSON, ctx *wasmplugin.EventContext) string {
	tr := h.cat.Tr(ctx.Locale())
	dateRange, err := utils.FormatDateRange(absence.DateFrom, absence.DateTo)
	if err != nil {
		exceptions.LogError(ctx, err)
		dateRange = absence.DateFrom + " - " + absence.DateTo
	}

	var typeName string
	if absence.RelatedTo != 0 {
		typeName = tr("absence_extend_type_" + absence.Type)
	} else {
		typeName = tr("absence_type_" + absence.Type)
	}

	statusName := tr("absence_status_" + string(absence.Status))

	createTime, err := utils.FormatDateRange(absence.CreateTime, absence.CreateTime)
	if err != nil {
		exceptions.LogError(ctx, err)
		createTime = "-"
	}

	msg := fmt.Sprintf(
		"%s\n\n%s: %d\n%s: %s\n%s: %s\n%s: %s\n%s: %s",
		tr("absence_title"),
		tr("absence_id"), absence.ID,
		tr("absence_type"), typeName,
		tr("absence_dates"), dateRange,
		tr("absence_status"), statusName,
		tr("absence_created_at"), createTime,
	)

	if absence.RelatedTo != 0 {
		msg += fmt.Sprintf("\n%s: %d", tr("absence_related_to"), absence.RelatedTo)
	}

	return msg
}

func (h *StudentHandler) processFiles(ctx *wasmplugin.EventContext) ([]*models.File, error) {
	var files []*models.File
	if !ctx.HasFiles() {
		return nil, fmt.Errorf("attachments_required")
	}

	if ctx.HasFiles() && len(ctx.Files()) > 3 {
		return nil, fmt.Errorf("files_attachments_count")
	}

	for _, f := range ctx.Files() {
		data, err := ctx.FileReadAll(f.ID)
		if err != nil {
			exceptions.LogError(ctx, err)
			continue
		}

		stored, err := ctx.FileStore(f.Name, f.MIMEType, f.FileType, data)
		if err != nil {
			exceptions.LogError(ctx, err)
			return nil, fmt.Errorf("save_file_failed")
		}

		files = append(files, &models.File{
			ID:       stored.ID,
			Name:     stored.Name,
			MIMEType: stored.MIMEType,
			FileType: stored.FileType,
		})
	}

	if len(files) == 0 {
		return nil, fmt.Errorf("failed_save_files")
	}
	return files, nil
}

func (h *StudentHandler) successfulReply(ctx *wasmplugin.EventContext, key string, args ...any) {
	tr := h.cat.Tr(ctx.Locale())
	msg := tr(key)
	if len(args) > 0 {
		msg = fmt.Sprintf(msg, args...)
	}
	ctx.Reply(wasmplugin.NewMessage(msg))
}
