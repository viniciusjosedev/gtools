package controllers

import (
	"gtools/common/response"
	"gtools/ent"
	usecases "gtools/modules/users/use-cases"

	"github.com/gin-gonic/gin"
)

type CreateUserDto struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

func createUser(cx *gin.Context, db *ent.Client) {
	var body CreateUserDto

	err := cx.ShouldBindJSON(&body)

	if err != nil {
		response.Wrap(cx, 400, nil, err)
		return
	}

	usecases.CreateUserUseCase(usecases.CreateUserUseCaseDto{Name: body.Name, Email: body.Email, Password: body.Password, Db: db, Cx: cx.Request.Context()})

	response.Wrap(cx, 201, nil, nil)
}

func UserController(app *gin.Engine, db *ent.Client) {
	app.POST("/user", func(cx *gin.Context) { createUser(cx, db) })
}
