package router

import (
	"gtools/ent"
	"gtools/modules/users/controllers"

	"github.com/gin-gonic/gin"
)

func StartAllRoutes(app *gin.Engine, db *ent.Client) {
	controllers.UserController(app, db)
}
