package router

import (
	"gtools/ent"

	"github.com/gin-gonic/gin"
)

func StartAllRoutes(app *gin.Engine, db *ent.Client) {
	app.GET("/", func(cx *gin.Context) {
		cx.String(200, "ok")
	})
}
