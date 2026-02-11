package routers

import (
	"gin-framework/controllers"

	"database/sql"

	"github.com/gin-gonic/gin"
)

func StartServer(db *sql.DB) *gin.Engine {
	router := gin.Default()
	router.POST("/bioskop", func(ctx *gin.Context) {
		controllers.CreateBioskop(ctx, db)
	})
	return router
}
