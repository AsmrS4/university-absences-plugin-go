package main

import (
	"absence-plugin/internal/handlers"
	"absence-plugin/internal/persistence"
	"absence-plugin/internal/usecases"
	"absence-plugin/internal/utils"
	"database/sql"
	"embed"
	"log"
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
	db             *sql.DB
	userRepo       *persistence.UserRepo
	absenceRepo    *persistence.AbsenceRepo
	studentUC      *usecases.StudentUseCases
	studentHandler *handlers.StudentHandler
)

func initDependencies() error {
	var err error
	db, err = persistence.OpenDBConnection()
	if err != nil {
		return err
	}

	userRepo = persistence.NewUserRepo(db)
	absenceRepo = persistence.NewAbsenceRepo(db)

	studentUC = usecases.NewStudentUseCases(db, absenceRepo, userRepo)

	studentHandler = handlers.NewStudentHandler(cat, studentUC, absences)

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
		Name:    "Табель учета пропусков.",
		Version: "1.0.12",
		Requirements: []wasmplugin.Requirement{
			wasmplugin.Database("Хранилище данных о пропусках").Build(),
			wasmplugin.File("Хранение загружаемых документов").Build(),
			wasmplugin.UserInfoReq("Получение данных о пользователе").Build(),
			wasmplugin.NotifyReq("Отправка уведомлений пользователям").Build(),
			wasmplugin.EventsReq("Публикация событий").Build(),
		},
		Migrations: wasmplugin.MigrationsFromFS(migrationsFS, "migrations"),
		Triggers: []wasmplugin.Trigger{
			create_absence(),
		},
	})
}

func create_absence() wasmplugin.Trigger {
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
				_, ok := absences[cbCtx.Input]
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
				node = node.Validate(field.Pattern)
			} else if field.Required {
				node = node.Validate(`.+`)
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
			"ru": "Создать заявку на получение пропуска",
			"en": "Apply for an absence application",
		},
		Nodes: nodes,
		Handler: func(ctx *wasmplugin.EventContext) error {
			studentHandler.CreateAbsenceRequest(ctx)
			return nil
		},
	}
}
