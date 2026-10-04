package main

import (
	"absence-plugin/internal/enums"
	"absence-plugin/internal/handlers"
	"absence-plugin/internal/http"
	"absence-plugin/internal/models"
	"absence-plugin/internal/persistence"
	"absence-plugin/internal/usecases"
	"absence-plugin/internal/utils"
	"database/sql"
	"embed"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"

	wasmplugin "github.com/SuperBotForge/sdk/go-sdk"
)

//go:embed i18n/*.toml
var i18nFS embed.FS

//go:embed migrations/*.sql
var migrationsFS embed.FS

//go:embed config/absences.yaml
var configFS embed.FS

var (
	cat = wasmplugin.NewCatalog("en").
		LoadFS(i18nFS, "i18n")
	absences map[string]utils.AbsencesTypeConfig
)

var (
	db                *sql.DB
	userRepo          *persistence.UserRepo
	absenceRepo       *persistence.AbsenceRepo
	absUC             *usecases.AbsenceUseCase
	studentUC         *usecases.StudentUseCases
	studentHandler    *handlers.StudentHandler
	teacherHandler    *handlers.TeacherHandler
	userController    *http.UserController
	absenceController *http.AbsenceController
)

func initDependencies() error {
	var err error
	db, err = persistence.OpenDBConnection()
	if err != nil {
		return err
	}

	userRepo = persistence.NewUserRepo(db)
	absenceRepo = persistence.NewAbsenceRepo(db)

	absUC = usecases.NewAbsenceUseCase(db, absenceRepo)
	studentUC = usecases.NewStudentUseCases(db, userRepo)

	studentHandler = handlers.NewStudentHandler(cat, studentUC, absUC, absences)
	teacherHandler = handlers.NewTeacherHandler(cat, studentUC, absUC)

	userController = http.NewUserController(userRepo)
	absenceController = http.NewAbsenceController(userRepo, absenceRepo, userController)
	return nil
}

func main() {
	if err := initDependencies(); err != nil {
		log.Fatalf("init failed: %v", err)
	}

	data, err := configFS.ReadFile("config/absences.yaml")
	if err != nil {
		panic(err)
	}

	absences, err = utils.ParseAbsenceTypes(data)
	if err != nil {
		panic(err)
	}
	_ = absences

	wasmplugin.Run(wasmplugin.Plugin{
		ID:      "absence-plugin",
		Name:    "Табель учета пропусков",
		Version: "1.4.20",
		Requirements: []wasmplugin.Requirement{
			wasmplugin.Database("Хранилище данных о пропусках").Build(),
			wasmplugin.File("Хранение загружаемых документов").Build(),
			wasmplugin.UserInfoReq("Получение данных о пользователе").Build(),
			wasmplugin.NotifyReq("Отправка уведомлений пользователям").Build(),
			wasmplugin.EventsReq("Публикация событий").Build(),
		},
		Migrations: wasmplugin.MigrationsFromFS(migrationsFS, "migrations"),
		Triggers: []wasmplugin.Trigger{
			helpStudentCommand(),
			createNewAbsenceRequestCommand(),
			getAbsencesOnPendingStatus(),
			getApprovedAbsencesCommand(),
			recallAbsenceCommand(),
			extendAbsenceCommand(),

			helpTeacherCommand(),
			getAbsencesToTeacherCommand(),

			getMeHttp(),
			getAbsenceDetailsHttp(),
			getExtensionRequestsHttp(),
			getArchiveHttp(),
			getRequestsHttp(),
			getAbsenceAttachmentsHttp(),
			getStudentDetails(),
			approveRequestHttp(),
			rejectRequestHttp(),
			generateReportHttp(),
			getStudentsHttp(),

			getAbsenceTypesHttp(),
			getAbsenceStatusesHttp(),

			notify(),
		},
	})
}

func helpStudentCommand() wasmplugin.Trigger {
	return wasmplugin.Trigger{
		Name: "help_absences",
		Type: wasmplugin.TriggerMessenger,
		Descriptions: map[string]string{
			"ru": "Помощь",
			"en": "Help",
		},
		Nodes: []wasmplugin.Node{
			wasmplugin.NewStep("absence_help").
				LocalizedText(cat.L("help_text"), wasmplugin.StylePlain).
				DynamicOptions("", func(cbCtx *wasmplugin.CallbackContext) []wasmplugin.Option {
					return []wasmplugin.Option{
						wasmplugin.Opt(cat.L("go_back")[cbCtx.Locale], "empty"),
					}
				}),
		},
		Handler: func(ctx *wasmplugin.EventContext) error {
			return nil
		},
	}
}

func helpTeacherCommand() wasmplugin.Trigger {
	return wasmplugin.Trigger{
		Name: "help_absences_t",
		Type: wasmplugin.TriggerMessenger,
		Descriptions: map[string]string{
			"ru": "Помощь(учитель)",
			"en": "Help",
		},
		Nodes: []wasmplugin.Node{
			wasmplugin.NewStep("absence_help").
				LocalizedText(cat.L("help_teacher_text"), wasmplugin.StylePlain).
				DynamicOptions("", func(cbCtx *wasmplugin.CallbackContext) []wasmplugin.Option {
					return []wasmplugin.Option{
						wasmplugin.Opt(cat.L("go_back")[cbCtx.Locale], "empty"),
					}
				}),
		},
		Handler: func(ctx *wasmplugin.EventContext) error {
			return nil
		},
	}
}

func createNewAbsenceRequestCommand() wasmplugin.Trigger {
	var nodes []wasmplugin.Node
	nodes = append(nodes,
		wasmplugin.NewStep("absence_type").
			LocalizedText(cat.L("select_type"), wasmplugin.StylePlain).
			DynamicOptions(
				"", func(ctx *wasmplugin.CallbackContext) []wasmplugin.Option {
					var opts []wasmplugin.Option
					for id, abs := range absences {
						label := strings.TrimSpace(abs.DisplayName[ctx.Locale])
						opts = append(opts, wasmplugin.Opt(label, id))
					}
					return opts
				},
			).
			ValidateFunc(func(cbCtx *wasmplugin.CallbackContext) bool {
				ok := enums.IsAbsenceTypeValid(absences[cbCtx.Input].ID)
				return ok
			}),
	)

	for id, abs := range absences {
		currentID := id
		for _, field := range abs.Fields {
			inSteps := false
			for _, step := range abs.Steps {
				if step.Field == field.Name {
					inSteps = true
					break
				}
			}
			if !inSteps {
				continue
			}

			stepName := currentID + "_" + field.Name
			node := wasmplugin.NewStep(stepName).
				LocalizedText(field.Label, wasmplugin.StylePlain).
				VisibleWhenFunc(func(ctx *wasmplugin.CallbackContext) bool {
					return ctx.Params["absence_type"] == currentID
				})
			if field.Pattern != "" {
				node = node.Validate(field.Pattern).ValidateFunc(func(ctx *wasmplugin.CallbackContext) bool {
					return utils.IsDateFormatValid(ctx.Input)
				})
			} else if field.Required {
				node = node.Validate(`.+`)
			} else if !field.Required {
				node = node.DynamicOptions("", func(cbCtx *wasmplugin.CallbackContext) []wasmplugin.Option {
					return []wasmplugin.Option{
						wasmplugin.Opt(cat.L("skip")[cbCtx.Locale], "-"),
					}
				})
			}
			nodes = append(nodes, node)
		}
	}

	nodes = append(nodes, wasmplugin.NewStep("attachments").
		LocalizedText(cat.L("upload_attachments"), wasmplugin.StylePlain).
		VisibleWhenFunc(func(ctx *wasmplugin.CallbackContext) bool {
			typ := ctx.Params["absence_type"]
			abs, ok := absences[typ]
			return ok && abs.RequiresAttachments
		}),
	)

	return wasmplugin.Trigger{
		Name: "create_absence",
		Type: wasmplugin.TriggerMessenger,
		Descriptions: map[string]string{
			"ru": "Запросить пропуск",
			"en": "Request to miss class(es)",
		},
		Nodes: nodes,
		Handler: func(ctx *wasmplugin.EventContext) error {
			studentHandler.CreateAbsenceRequest(ctx)
			return nil
		},
	}
}

func getAbsencesOnPendingStatus() wasmplugin.Trigger {
	return wasmplugin.Trigger{
		Name: "get_absences",
		Type: wasmplugin.TriggerMessenger,
		Descriptions: map[string]string{
			"ru": "Отправленные заявки",
			"en": "My sent applications",
		},
		Nodes: []wasmplugin.Node{
			wasmplugin.NewStep("absence_id").
				LocalizedText(cat.L("absences_list"), wasmplugin.StylePlain).
				DynamicOptions("", func(cbCtx *wasmplugin.CallbackContext) []wasmplugin.Option {
					absences, err := studentHandler.GetAbsenceRequests(cbCtx)
					if err != nil || len(absences) == 0 {
						return []wasmplugin.Option{
							wasmplugin.Opt(cat.L("empty_absences")[cbCtx.Locale], "empty"),
						}
					}
					opts := make([]wasmplugin.Option, len(absences))

					for i, absence := range absences {
						dateRange, _ := utils.FormatDateRange(absence.DateFrom, absence.DateTo)
						title := fmt.Sprintf("%s [%s]", cat.L(absence.Type)[cbCtx.Locale], dateRange)
						opts[i] = wasmplugin.Opt(title, strconv.FormatInt(absence.ID, 10))
					}
					opts = append(opts, wasmplugin.Opt(cat.L("go_back")[cbCtx.Locale], "empty"))
					return opts
				}),
		},
		Handler: func(ctx *wasmplugin.EventContext) error {
			if isAbsenceMissing(ctx) {
				return nil
			}
			return studentHandler.GetDetails(ctx)
		},
	}
}

func getApprovedAbsencesCommand() wasmplugin.Trigger {
	return wasmplugin.Trigger{
		Name: "get_approved",
		Type: wasmplugin.TriggerMessenger,
		Descriptions: map[string]string{
			"ru": "Одобренные заявки",
			"en": "Approved applications",
		},
		Nodes: []wasmplugin.Node{
			wasmplugin.NewStep("absence_id").
				LocalizedText(cat.L("absences_approved_list"), wasmplugin.StylePlain).
				DynamicOptions("", func(cbCtx *wasmplugin.CallbackContext) []wasmplugin.Option {
					absences, err := studentHandler.GetApprovedAbsences(cbCtx)
					if err != nil || len(absences) == 0 {
						return []wasmplugin.Option{
							wasmplugin.Opt(cat.L("empty_absences")[cbCtx.Locale], "empty"),
						}
					}
					opts := make([]wasmplugin.Option, len(absences))

					for i, absence := range absences {
						dateRange, _ := utils.FormatDateRange(absence.DateFrom, absence.DateTo)
						title := fmt.Sprintf("%s [%s]", cat.L(absence.Type)[cbCtx.Locale], dateRange)
						opts[i] = wasmplugin.Opt(title, strconv.FormatInt(absence.ID, 10))
					}
					opts = append(opts, wasmplugin.Opt(cat.L("go_back")[cbCtx.Locale], "empty"))
					return opts
				}),
		},
		Handler: func(ctx *wasmplugin.EventContext) error {
			if isAbsenceMissing(ctx) {
				return nil
			}
			return studentHandler.GetDetails(ctx)
		},
	}
}

func recallAbsenceCommand() wasmplugin.Trigger {
	return wasmplugin.Trigger{
		Name: "recall_absence",
		Type: wasmplugin.TriggerMessenger,
		Descriptions: map[string]string{
			"ru": "Отозвать заявку",
			"en": "Withdraw the application",
		},
		Nodes: []wasmplugin.Node{
			wasmplugin.NewStep("absence_id").
				LocalizedText(cat.L("absence_to_recall_list"), wasmplugin.StylePlain).
				DynamicOptions("", func(cbCtx *wasmplugin.CallbackContext) []wasmplugin.Option {
					absences, err := studentHandler.GetAbsenceRequests(cbCtx)
					if err != nil || len(absences) == 0 {
						return []wasmplugin.Option{
							wasmplugin.Opt(cat.L("empty_absences")[cbCtx.Locale], "empty"),
						}
					}
					opts := make([]wasmplugin.Option, len(absences))

					for i, absence := range absences {
						dateRange, _ := utils.FormatDateRange(absence.DateFrom, absence.DateTo)
						title := fmt.Sprintf("%s [%s]", cat.L(absence.Type)[cbCtx.Locale], dateRange)
						opts[i] = wasmplugin.Opt(title, strconv.FormatInt(absence.ID, 10))
					}
					opts = append(opts, wasmplugin.Opt(cat.L("go_back")[cbCtx.Locale], "empty"))
					return opts
				}),
			wasmplugin.NewStep("confirm_cancellation").
				LocalizedText(cat.L("confirm_cancel_order"), wasmplugin.StyleHeader).
				DynamicOptions("",
					func(cbCtx *wasmplugin.CallbackContext) []wasmplugin.Option {
						return []wasmplugin.Option{
							wasmplugin.Opt(cat.L("yes")[cbCtx.Locale], "yes"),
							wasmplugin.Opt(cat.L("no")[cbCtx.Locale], "no"),
						}
					},
				).VisibleWhen(
				wasmplugin.And(
					wasmplugin.ParamNeq("absence_id", "empty"),
					wasmplugin.ParamNeq("absence_id", ""),
				),
			),
		},
		Handler: func(ctx *wasmplugin.EventContext) error {
			if isAbsenceMissing(ctx) {
				return nil
			}
			studentHandler.RecallAbsenceRequest(ctx)
			return nil
		},
	}
}

func getAbsencesToTeacherCommand() wasmplugin.Trigger {
	return wasmplugin.Trigger{
		Name: "get_student_absences",
		Type: wasmplugin.TriggerMessenger,
		Descriptions: map[string]string{
			"ru": "Найти пропуски студента(учитель)",
			"en": "Find a student's absence",
		},
		Nodes: []wasmplugin.Node{
			wasmplugin.NewStep("group_code").
				LocalizedText(cat.L("enter_group_code"), wasmplugin.StylePlain).
				Validate(`.+`).
				Validate(`^[0-9]{6}$`),
			wasmplugin.NewStep("student_fullname").
				LocalizedText(cat.L("enter_fullname"), wasmplugin.StylePlain).
				Validate(`.+`).
				ValidateFunc(func(ctx *wasmplugin.CallbackContext) bool {
					return utils.ValidateFIO(ctx.Input)
				}),
			wasmplugin.NewStep("selected_student_id").
				LocalizedText(cat.L("student_list"), wasmplugin.StylePlain).
				DynamicOptions("", func(cbCtx *wasmplugin.CallbackContext) []wasmplugin.Option {
					students, err := teacherHandler.FindStudents(cbCtx)
					if err != nil || len(students) == 0 {
						return []wasmplugin.Option{
							wasmplugin.Opt(cat.L("empty_students")[cbCtx.Locale], "empty"),
						}
					}

					opts := make([]wasmplugin.Option, len(students))

					for i, student := range students {
						title := fmt.Sprintf("%s", student.FullName)
						opts[i] = wasmplugin.Opt(title, strconv.FormatInt(student.UserID, 10))
					}
					opts = append(opts, wasmplugin.Opt(cat.L("go_back")[cbCtx.Locale], "empty"))
					return opts
				}),
			wasmplugin.ConditionalBranch(
				wasmplugin.When(
					wasmplugin.ParamNeq("selected_student_id", "empty"),
					wasmplugin.NewStep("filter_date_from").
						LocalizedText(cat.L("enter_date_from"), wasmplugin.StylePlain).
						Validate(`^(0[1-9]|[12][0-9]|3[01])\.(0[1-9]|1[0-2])\.(19|20)\d\d$`).
						ValidateFunc(func(ctx *wasmplugin.CallbackContext) bool {
							return utils.IsDateFormatValid(ctx.Input)
						}),
					wasmplugin.NewStep("filter_date_to").
						LocalizedText(cat.L("enter_date_to"), wasmplugin.StylePlain).
						Validate(`^(0[1-9]|[12][0-9]|3[01])\.(0[1-9]|1[0-2])\.(19|20)\d\d$`).
						ValidateFunc(func(ctx *wasmplugin.CallbackContext) bool {
							return utils.IsDateFormatValid(ctx.Input)
						}),
					wasmplugin.NewStep("absence_id").
						LocalizedText(cat.L("absences_list"), wasmplugin.StylePlain).
						DynamicOptions("", func(ctx *wasmplugin.CallbackContext) []wasmplugin.Option {
							absences, err := teacherHandler.FindAbsencesByStudent(ctx)
							if err != nil || len(absences) == 0 {
								return []wasmplugin.Option{
									wasmplugin.Opt(cat.L("empty_absences")[ctx.Locale], "empty"),
								}
							}
							opts := make([]wasmplugin.Option, len(absences))

							for i, absence := range absences {
								dateRange, _ := utils.FormatDateRange(absence.DateFrom, absence.DateTo)
								title := fmt.Sprintf("%s [%s]", cat.L(absence.Type)[ctx.Locale], dateRange)
								opts[i] = wasmplugin.Opt(title, strconv.FormatInt(absence.ID, 10))
							}
							opts = append(opts, wasmplugin.Opt(cat.L("go_back")[ctx.Locale], "empty"))
							return opts
						}),
				),
			),
		},
		Handler: func(ctx *wasmplugin.EventContext) error {
			if isAbsenceMissing(ctx) {
				return nil
			}
			return studentHandler.GetDetails(ctx)
		},
	}
}

func isAbsenceMissing(ctx *wasmplugin.EventContext) bool {
	absenceID := ctx.Param("absence_id")
	return absenceID == "" || absenceID == "empty"
}

func extendAbsenceCommand() wasmplugin.Trigger {
	return wasmplugin.Trigger{
		Name: "extend_absence",
		Type: wasmplugin.TriggerMessenger,
		Descriptions: map[string]string{
			"ru": "Продлить пропуск",
			"en": "Renew absence",
		},
		Nodes: []wasmplugin.Node{
			wasmplugin.NewStep("absence_id").
				LocalizedText(cat.L("absence_to_extend_list"), wasmplugin.StylePlain).
				DynamicOptions("", func(cbCtx *wasmplugin.CallbackContext) []wasmplugin.Option {
					absences, err := studentHandler.GetApprovedAbsences(cbCtx)
					if err != nil || len(absences) == 0 {
						return []wasmplugin.Option{
							wasmplugin.Opt(cat.L("empty_absences")[cbCtx.Locale], "empty"),
						}
					}
					opts := make([]wasmplugin.Option, len(absences))

					for i, absence := range absences {
						dateRange, _ := utils.FormatDateRange(absence.DateFrom, absence.DateTo)
						title := fmt.Sprintf("%s [%s]", cat.L(absence.Type)[cbCtx.Locale], dateRange)
						opts[i] = wasmplugin.Opt(title, strconv.FormatInt(absence.ID, 10))
					}
					opts = append(opts, wasmplugin.Opt(cat.L("cancel")[cbCtx.Locale], "empty"))
					return opts
				}),
			wasmplugin.NewStep("filter_date_to").
				LocalizedText(cat.L("enter_date_to"), wasmplugin.StylePlain).
				Validate(`^(0[1-9]|[12][0-9]|3[01])\.(0[1-9]|1[0-2])\.(19|20)\d\d$`).
				ValidateFunc(func(ctx *wasmplugin.CallbackContext) bool {
					return utils.IsDateFormatValid(ctx.Input)
				}).
				VisibleWhen(
					wasmplugin.And(
						wasmplugin.ParamNeq("absence_id", "empty"),
						wasmplugin.ParamNeq("absence_id", ""),
					)),
			wasmplugin.NewStep("attachments").
				LocalizedText(cat.L("upload_attachments"), wasmplugin.StylePlain).VisibleWhen(
				wasmplugin.And(
					wasmplugin.ParamNeq("absence_id", "empty"),
					wasmplugin.ParamNeq("absence_id", ""),
				)),
		},
		Handler: func(ctx *wasmplugin.EventContext) error {
			absenceID := ctx.Param("absence_id")
			if absenceID == "" || absenceID == "empty" {
				return nil
			}
			studentHandler.ExtendAbsence(ctx)
			return nil
		},
	}
}

func getMeHttp() wasmplugin.Trigger {
	return wasmplugin.Trigger{
		Name:        "api_me",
		Description: "Получить данные об авторизованном пользователе",
		Type:        wasmplugin.TriggerHTTP,
		Path:        "/api/user/me",
		Methods:     []string{"GET"},
		Handler: func(ctx *wasmplugin.EventContext) error {
			userController.GetCurrentProfile(ctx)
			return nil
		},
	}
}

func getRequestsHttp() wasmplugin.Trigger {
	return wasmplugin.Trigger{
		Name:        "api_get_absences",
		Description: "Получить список заявок на получение пропуска занятия(-ий)",
		Type:        wasmplugin.TriggerHTTP,
		Path:        "/api/absence/all",
		Methods:     []string{"GET"},
		Handler: func(ctx *wasmplugin.EventContext) error {
			absenceController.GetAbsenceRequests(ctx)
			return nil
		},
	}
}

func getArchiveHttp() wasmplugin.Trigger {
	return wasmplugin.Trigger{
		Name:        "api_get_history",
		Description: "Получить историю пропусков занятия(-ий)",
		Type:        wasmplugin.TriggerHTTP,
		Path:        "/api/absence/history",
		Methods:     []string{"GET"},
		Handler: func(ctx *wasmplugin.EventContext) error {
			absenceController.GetAbsenceHistoryRequests(ctx)
			return nil
		},
	}
}

func getAbsenceAttachmentsHttp() wasmplugin.Trigger {
	return wasmplugin.Trigger{
		Name:        "api_get_attachments",
		Description: "Получить список приложенных документов к заявке",
		Type:        wasmplugin.TriggerHTTP,
		Path:        "/api/absence/attachments",
		Methods:     []string{"GET"},
		Handler: func(ctx *wasmplugin.EventContext) error {
			absenceController.GetAbsenceAttachments(ctx)
			return nil
		},
	}
}

func getAbsenceDetailsHttp() wasmplugin.Trigger {
	return wasmplugin.Trigger{
		Name:        "api_get_details",
		Description: "Получить детали заявки",
		Type:        wasmplugin.TriggerHTTP,
		Path:        "/api/absence/details",
		Methods:     []string{"GET"},
		Handler: func(ctx *wasmplugin.EventContext) error {
			absenceController.GetAbsenceDetails(ctx)
			return nil
		},
	}
}

func getExtensionRequestsHttp() wasmplugin.Trigger {
	return wasmplugin.Trigger{
		Name:        "api_get_to_extension",
		Description: "Получить зявки на продление",
		Type:        wasmplugin.TriggerHTTP,
		Path:        "/api/absence/extend",
		Methods:     []string{"GET"},
		Handler: func(ctx *wasmplugin.EventContext) error {
			absenceController.GetAbsenceToExtend(ctx)
			return nil
		},
	}
}

func approveRequestHttp() wasmplugin.Trigger {
	return wasmplugin.Trigger{
		Name:        "api_approve_request",
		Description: "Одобрить получение пропуска",
		Type:        wasmplugin.TriggerHTTP,
		Path:        "/api/absence/approve",
		Methods:     []string{"POST"},
		Handler: func(ctx *wasmplugin.EventContext) error {
			absenceController.Approve(ctx)
			return nil
		},
	}
}

func rejectRequestHttp() wasmplugin.Trigger {
	return wasmplugin.Trigger{
		Name:        "api_reject_request",
		Description: "Отклонить получение пропуска",
		Type:        wasmplugin.TriggerHTTP,
		Path:        "/api/absence/reject",
		Methods:     []string{"DELETE"},
		Handler: func(ctx *wasmplugin.EventContext) error {
			absenceController.Reject(ctx)
			return nil
		},
	}
}

func generateReportHttp() wasmplugin.Trigger {
	return wasmplugin.Trigger{
		Name:        "api_report",
		Description: "Генерация отчета",
		Type:        wasmplugin.TriggerHTTP,
		Path:        "/api/absence/report",
		Methods:     []string{"GET"},
		Handler: func(ctx *wasmplugin.EventContext) error {
			absenceController.ExportAbsenceReport(ctx)
			return nil
		},
	}
}

func getAbsenceTypesHttp() wasmplugin.Trigger {
	return wasmplugin.Trigger{
		Name:        "api_get_absence_types",
		Description: "Получить доступные типы пропусков",
		Type:        wasmplugin.TriggerHTTP,
		Path:        "/api/absence/types",
		Methods:     []string{"GET"},
		Handler: func(ctx *wasmplugin.EventContext) error {
			ctx.JSON(200, enums.TypeOptions())
			return nil
		},
	}
}

func getStudentDetails() wasmplugin.Trigger {
	return wasmplugin.Trigger{
		Name:        "api_get_student_details",
		Description: "Получить данные о студенте",
		Type:        wasmplugin.TriggerHTTP,
		Path:        "/api/absence/student",
		Methods:     []string{"GET"},
		Handler: func(ctx *wasmplugin.EventContext) error {
			userController.GetStudentDetails(ctx)
			return nil
		},
	}
}

func getStudentsHttp() wasmplugin.Trigger {
	return wasmplugin.Trigger{
		Name:        "api_get_astudents",
		Description: "Получить список студентов",
		Type:        wasmplugin.TriggerHTTP,
		Path:        "/api/absence/students",
		Methods:     []string{"GET"},
		Handler: func(ctx *wasmplugin.EventContext) error {
			userController.GetStudents(ctx)
			return nil
		},
	}
}

func getAbsenceStatusesHttp() wasmplugin.Trigger {
	return wasmplugin.Trigger{
		Name:        "api_get_absence_statuses",
		Description: "Получить доступные статусы пропусков",
		Type:        wasmplugin.TriggerHTTP,
		Path:        "/api/absence/statuses",
		Methods:     []string{"GET"},
		Handler: func(ctx *wasmplugin.EventContext) error {
			ctx.JSON(200, enums.StatusOptions())
			return nil
		},
	}
}

func notify() wasmplugin.Trigger {
	return wasmplugin.Trigger{
		Name:  "on_change_status",
		Type:  wasmplugin.TriggerEvent,
		Topic: "absence.change",
		Handler: func(ctx *wasmplugin.EventContext) error {
			var payload models.AbsenceStatusEvent
			if err := json.Unmarshal(ctx.Event.Payload, &payload); err != nil {
				ctx.LogError(fmt.Sprintf("notification listener error: %s", err.Error()))
				return nil
			}

			tr := cat.Tr(payload.Locale)

			var message string

			if payload.Reason != "" {
				message = fmt.Sprintf(tr(payload.MessageKey), payload.AbsenceID, payload.Reason)
			} else {
				message = fmt.Sprintf(tr(payload.MessageKey), payload.AbsenceID)
			}
			msg := wasmplugin.NewMessage(message)
			return ctx.NotifyRecipients().
				User(payload.UserID).
				Message(msg).
				Priority(wasmplugin.PriorityNormal).
				Send()
		},
	}
}
