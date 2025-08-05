package routes

import (
	"appGO/controllers"
	"appGO/middleware"

	"github.com/gin-gonic/gin"
)

type VersionRouteController struct {
	VersionController controllers.VersionController
}

func NewRouteVersionController(VersionController controllers.VersionController) VersionRouteController {
	return VersionRouteController{VersionController}
}

func (pc *VersionRouteController) VersionRoute(rg *gin.RouterGroup) {

	router := rg.Group("version")
	router.Use(middleware.CheckPaseto())
	router.GET("/", pc.VersionController.FindVersion)
	router.GET("/latest", pc.VersionController.FindLatestVersion)
}
