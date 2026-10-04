package guard

import wasmplugin "github.com/SuperBotForge/sdk/go-sdk"

func HasStudentPermission(ctx *wasmplugin.EventContext) bool {
	userID := ctx.Messenger.UserID
	user, err := ctx.GetUserInfo(userID)

	if user.TsuAccountsID == "" || !user.TsuLinked || err != nil {
		return false
	}
	return user.IsStudent
}

func HasTeacherPermission(ctx *wasmplugin.EventContext) bool {
	userID := ctx.Messenger.UserID
	user, err := ctx.GetUserInfo(userID)

	if user.TsuAccountsID == "" || !user.TsuLinked || err != nil {
		return false
	}
	return user.IsTeacher
}

func HasDeanPermission(ctx *wasmplugin.EventContext) bool {
	userID := ctx.Messenger.UserID
	user, err := ctx.GetUserInfo(userID)

	if user.TsuAccountsID == "" || !user.TsuLinked || err != nil {
		return false
	}
	return user.IsDeanOffice
}
