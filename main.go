package main

import (
	"fmt"
	"gtools/database"
	"gtools/env"
	"gtools/router"

	"github.com/charmbracelet/log"
	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"
)

func main() {
	env.LoadEnv()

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

	app.Run(fmt.Sprintf(":%v", env.GetEnv("PORT")))
}
