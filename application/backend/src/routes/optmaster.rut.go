package routes

import (
	"appGO/controllers"
	"appGO/middleware"

	"github.com/gin-gonic/gin"
)

type OptMasterRouteController struct {
	OptMasterController controllers.OptMasterController
}

func NewRouteOptMasterController(OptMasterController controllers.OptMasterController) OptMasterRouteController {
	return OptMasterRouteController{OptMasterController}
}

func (pc *OptMasterRouteController) OptMasterRoute(rg *gin.RouterGroup) {

	router := rg.Group("optmaster")
	// router.Use(middleware.DeserializeUser())
	router.Use(middleware.CheckPaseto())
	router.POST("/", pc.OptMasterController.CreateOptMaster)
	router.GET("/", pc.OptMasterController.FindOptMaster)
	router.PUT("/:Id", pc.OptMasterController.UpdateOptMaster)
	router.GET("/:Id", pc.OptMasterController.FindOptMasterById)
	router.DELETE("/:Id", pc.OptMasterController.DeleteOptMaster)
}
