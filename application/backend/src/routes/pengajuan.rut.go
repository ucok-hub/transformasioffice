package routes

import (
	"appGO/controllers"
	"appGO/middleware"

	"github.com/gin-gonic/gin"
)

type PengajuanRouteController struct {
	PengajuanController controllers.PengajuanController
}

func NewRoutePengajuanController(PengajuanController controllers.PengajuanController) PengajuanRouteController {
	return PengajuanRouteController{PengajuanController}
}

func (pc *PengajuanRouteController) PengajuanRoute(rg *gin.RouterGroup) {

	router := rg.Group("Pengajuan")
	// router.Use(middleware.DeserializeUser())
	router.Use(middleware.CheckPaseto())
	router.POST("/", pc.PengajuanController.CreatePengajuan)
	// router.PUT("/:Id", pc.PengajuanController.UpdatePengajuan)
	// router.DELETE("/:Id", pc.PengajuanController.DeletePengajuan)
	// router.GET("/", pc.PengajuanController.FindPengajuan)
	// router.GET("/:Id", pc.PengajuanController.FindPengajuanById)
}
