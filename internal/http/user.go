package http

import (
	"fmt"

	wasmplugin "github.com/SuperBotForge/sdk/go-sdk"
)

type UserController struct{}

func NewUserController() *UserController {
	return &UserController{}
}

func (c *UserController) GetCurrentProfile(ctx *wasmplugin.EventContext) {
	authorized := c.СheckAuthorization(ctx)
	if !authorized {
		return
	}
	user := c.getUserDetails(ctx)
	if user == nil {
		return
	}
	ctx.JSON(200, map[string]interface{}{
		"id":        user.ID,
		"full_name": user.FullName,
		"is_dean":   user.IsDeanOffice,
	})
}

func (c *UserController) replyServerError(ctx *wasmplugin.EventContext, err error) {
	ctx.LogError(fmt.Sprintf("http server error processing: %+v", err))
	ctx.JSON(500, map[string]string{"error": "internal server error"})
}

func (c *UserController) getUserDetails(ctx *wasmplugin.EventContext) *wasmplugin.UserInfo {
	userID := ctx.HTTP.Auth.UserID
	details, err := ctx.GetUserInfo(userID)
	if err != nil {
		c.replyServerError(ctx, err)
		return nil
	}
	return details
}

func (c *UserController) СheckAuthorization(ctx *wasmplugin.EventContext) bool {
	auth := ctx.HTTP.Auth
	if auth == nil || auth.Kind != "user" {
		ctx.JSON(401, map[string]string{"error": "authentication required"})
		return false
	}

	userDetails := c.getUserDetails(ctx)
	if !userDetails.IsDeanOffice {
		ctx.JSON(403, map[string]string{"error": "permission denied"})
		return false
	}
	return true
}
