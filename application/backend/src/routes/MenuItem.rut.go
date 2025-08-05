package routes

import (
	"appGO/controllers"
	"appGO/middleware"

	"github.com/gin-gonic/gin"
)

type MenuItemRouteController struct {
	MenuItemController controllers.MenuItemController
}

func NewRouteMenuItemController(MenuItemController controllers.MenuItemController) MenuItemRouteController {
	return MenuItemRouteController{MenuItemController}
}

func (pc *MenuItemRouteController) MenuItemRoute(rg *gin.RouterGroup) {

	router := rg.Group("MenuItem")
	router.Use(middleware.CheckPaseto())
	router.POST("/", pc.MenuItemController.FindMenuItemByRole)
}
