package main

import (
	"embed"

	wasmplugin "github.com/SuperBotForge/sdk/go-sdk"
)

//go:embed i18n/*.toml
var i18nFS embed.FS

//go:embed migrations/*.sql
var migrationsFS embed.FS

var (
	cat = wasmplugin.NewCatalog("en").
		LoadFS(i18nFS, "i18n")
)

func main() {
	wasmplugin.Run(wasmplugin.Plugin{
		ID:      "absence-plugin",
		Name:    "Табель учета пропусков студентов.",
		Version: "1.0.0",
		Requirements: []wasmplugin.Requirement{
			wasmplugin.Database("Хранилище данных о пропусках").Build(),
			wasmplugin.File("Хранение загружаемых документов").Build(),
			wasmplugin.UserInfoReq("Получение данных о пользователе").Build(),
			wasmplugin.NotifyReq("Отправка уведомлений пользователям").Build(),
			wasmplugin.EventsReq("Публикация событий").Build(),
		},
		Triggers: []wasmplugin.Trigger{
			{},
		},
	})
}
