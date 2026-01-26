package controllers

import (
	"fmt"
	"gtools/ent"
	usecases "gtools/modules/users/use-cases"

	"github.com/gin-gonic/gin"
)

func createUser(cx *gin.Context, db *ent.Client) {
	var body map[string]string;

	cx.BindJSON(&body)

	fmt.Println(body)

	usecases.CreateUserUseCase(usecases.CreateUserUseCaseDto{Name: body["name"], Email: body["email"], Password: body["password"], Db: db, Cx: cx.Request.Context()})

	cx.String(200, "ok")
}

func UserController(app *gin.Engine, db *ent.Client) {
	app.POST("/", func(cx *gin.Context) { createUser(cx, db) })
}
