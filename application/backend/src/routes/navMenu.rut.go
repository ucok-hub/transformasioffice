package routes

import (
	"appGO/controllers"

	"github.com/gin-gonic/gin"
)

type NavMenuRouteController struct {
	NavMenuController controllers.NavMenuController
}

func NewRouteNavMenuController(NavMenuController controllers.NavMenuController) NavMenuRouteController {
	return NavMenuRouteController{NavMenuController}
}

func (pc *NavMenuRouteController) NavMenuRoute(rg *gin.RouterGroup) {

	router := rg.Group("navmenu")
	router.POST("/", pc.NavMenuController.FindNavMenu)
}
