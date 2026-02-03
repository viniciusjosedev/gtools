package api

import (
	"fmt"
	"gtools/database"
	"gtools/env"
	"gtools/router"

	"github.com/charmbracelet/log"
	"github.com/gin-gonic/gin"
)

func SetupApi() *gin.Engine {
	db := database.StartDatabase()

	app := gin.New()

	app.Use(func(cx *gin.Context) {
		cx.Next()

		log.Info(cx.Request.Method, cx.Request.URL.Path, cx.Writer.Status())
	})

	router.StartAllRoutes(app, db)

	app.Use(func(cx *gin.Context) {
		status := cx.Writer.Status()

		fmt.Println(status)
	})

	if env.GetEnv("GO_ENV") == "test" {
		return app
	}

	app.Run(fmt.Sprintf(":%v", env.GetEnv("PORT")))

	return app
}
