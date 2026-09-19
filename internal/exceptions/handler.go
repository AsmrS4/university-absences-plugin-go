package exceptions

import (
	"fmt"

	wasmplugin "github.com/SuperBotForge/sdk/go-sdk"
)

type ErrorHandler struct {
	ctx *wasmplugin.EventContext
	cat *wasmplugin.Catalog
}

func NewErrorHandler(ctx *wasmplugin.EventContext, cat *wasmplugin.Catalog) *ErrorHandler {
	return &ErrorHandler{ctx: ctx, cat: cat}
}

func (e *ErrorHandler) HandleError(err error, msgKey string) {
	if err == nil {
		return
	}
	e.sendMessage(err, msgKey)
}

func (e *ErrorHandler) LogError(err error) {
	if err == nil {
		return
	}
	if e.ctx != nil {
		var pluginID = e.ctx.PluginID
		var triggerName = e.ctx.TriggerName
		var timestamp = e.ctx.Timestamp
		var userID = e.ctx.Messenger.UserID
		var commandName = e.ctx.Messenger.CommandName

		logLine := fmt.Sprintf(
			"level=error'\t'plugin=%s'\t'trigger_name=%s'\t'command=%s'\t'user_id=%d'\t'timestamp=%s'\t'err=%s",
			pluginID, triggerName, commandName, userID, timestamp, err.Error(),
		)
		e.ctx.LogError(fmt.Sprintf(logLine))
		return
	}
	e.ctx.LogError(fmt.Sprintf("exception occured: %v", err))
}

func (e *ErrorHandler) sendMessage(err error, msgKey string) {
	if msgKey != "" {
		e.ctx.Reply(wasmplugin.NewLocalizedMessage(e.cat.L(msgKey)))
		return
	}
	e.ctx.Reply(wasmplugin.NewLocalizedMessage(e.cat.L("error_default")))
}
