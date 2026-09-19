package exceptions

import (
	"fmt"

	wasmplugin "github.com/SuperBotForge/sdk/go-sdk"
)

type ErrorHandler struct {
	ctx *wasmplugin.EventContext
	cat *wasmplugin.Catalog
}

func HandleError(ctx *wasmplugin.EventContext, cat *wasmplugin.Catalog, err error, msgKey string) {
	if msgKey != "" {
		ctx.Reply(wasmplugin.NewLocalizedMessage(cat.L(msgKey)))
		return
	}
	ctx.Reply(wasmplugin.NewLocalizedMessage(cat.L("error_default")))
}

func LogError(ctx *wasmplugin.EventContext, err error) {
	if err == nil {
		return
	}
	if ctx != nil {
		var pluginID = ctx.PluginID
		var triggerName = ctx.TriggerName
		var timestamp = ctx.Timestamp
		var userID = ctx.Messenger.UserID
		var commandName = ctx.Messenger.CommandName

		logLine := fmt.Sprintf(
			"level=error'\t'plugin=%s'\t'trigger_name=%s'\t'command=%s'\t'user_id=%d'\t'timestamp=%d'\t'err=%s",
			pluginID, triggerName, commandName, userID, timestamp, err.Error(),
		)
		ctx.LogError(fmt.Sprintf(logLine))
		return
	}
	ctx.LogError(fmt.Sprintf("exception occured: %v", err))
}
