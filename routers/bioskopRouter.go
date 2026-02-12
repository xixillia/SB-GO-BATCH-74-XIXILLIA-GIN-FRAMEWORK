package routers

import (
	"gin-framework/controllers"

	"database/sql"

	"github.com/gin-gonic/gin"
)

func StartServer(db *sql.DB) *gin.Engine {
	router := gin.Default()

	//Get
	router.GET("/bioskop", func(ctx *gin.Context) {
		controllers.GetBioskop(ctx, db)
	})

	//Create
	router.POST("/bioskop", func(ctx *gin.Context) {
		controllers.CreateBioskop(ctx, db)
	})

	//Update
	router.PUT("/bioskop/:id", func(ctx *gin.Context) {
		controllers.UpdateBioskop(ctx, db)
	})

	//Delete
	router.DELETE("/bioskop/:id", func(ctx *gin.Context) {
		controllers.DeleteBioskop(ctx, db)
	})

	return router
}
