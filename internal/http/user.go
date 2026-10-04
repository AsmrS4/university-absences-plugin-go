package http

import (
	"absence-plugin/internal/exceptions"
	"absence-plugin/internal/models"
	"absence-plugin/internal/persistence"
	"absence-plugin/internal/utils"
	"fmt"

	wasmplugin "github.com/SuperBotForge/sdk/go-sdk"
)

type UserController struct {
	userRepo *persistence.UserRepo
}

func NewUserController(userRepo *persistence.UserRepo) *UserController {
	return &UserController{userRepo: userRepo}
}

func (c *UserController) GetStudentDetails(ctx *wasmplugin.EventContext) {
	id, err := utils.ParseQueryID(ctx, "student_id")
	if err != nil {
		c.replyServerError(ctx, err)
	}

	details, err := c.userRepo.FindStudentDetails(id)
	if err != nil {
		c.replyServerError(ctx, err)
	}
	if details == nil {
		ctx.JSON(404, map[string]string{"error": "student not found"})
	}

	ctx.JSON(200, details)
}

func (c *UserController) GetStudents(ctx *wasmplugin.EventContext) {
	fullName := ctx.HTTP.Query["student_name"]
	students, err := c.userRepo.FindStudent(fullName)
	fallback := make([]models.UserShort, 0)
	if err != nil {
		exceptions.LogError(ctx, err)
		ctx.JSON(200, fallback)
	} else {
		if students != nil {
			ctx.JSON(200, students)
		} else {
			ctx.JSON(200, fallback)
		}
	}
}

func (c *UserController) GetCurrentProfile(ctx *wasmplugin.EventContext) {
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
