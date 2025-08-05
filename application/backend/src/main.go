package main

import (
	"log"
	"net/http"

	"appGO/controllers"
	"appGO/initializers"
	"appGO/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

var (
	server              *gin.Engine
	AuthController      controllers.AuthController
	AuthRouteController routes.AuthRouteController

	UserController      controllers.UserController
	UserRouteController routes.UserRouteController

	NavMenuController      controllers.NavMenuController
	NavMenuRouteController routes.NavMenuRouteController

	MenuItemController      controllers.MenuItemController
	MenuItemRouteController routes.MenuItemRouteController

	PengajuanController      controllers.PengajuanController
	PengajuanRouteController routes.PengajuanRouteController

	OptMasterController      controllers.OptMasterController
	OptMasterRouteController routes.OptMasterRouteController

	VersionController      controllers.VersionController
	VersionRouteController routes.VersionRouteController
)

func init() {
	config, err := initializers.LoadConfig(".")
	if err != nil {
		log.Fatal("🚀 Could not load environment variables", err)
	}

	gin.SetMode(gin.ReleaseMode)
	if !config.Production {
		gin.SetMode(gin.DebugMode)
	}

	initializers.ConnectDB(&config)

	AuthController = controllers.NewAuthController(initializers.DB)
	AuthRouteController = routes.NewAuthRouteController(AuthController)

	UserController = controllers.NewUserController(initializers.DB)
	UserRouteController = routes.NewRouteUserController(UserController)

	NavMenuController = controllers.NewNavMenuController(initializers.DB)
	NavMenuRouteController = routes.NewRouteNavMenuController(NavMenuController)

	MenuItemController = controllers.NewMenuItemController(initializers.DB)
	MenuItemRouteController = routes.NewRouteMenuItemController(MenuItemController)

	PengajuanController = controllers.NewPengajuanController(initializers.DB, initializers.DB2)
	PengajuanRouteController = routes.NewRoutePengajuanController(PengajuanController)

	OptMasterController = controllers.NewOptMasterController(initializers.DB)
	OptMasterRouteController = routes.NewRouteOptMasterController(OptMasterController)

	VersionController = controllers.NewVersionController(initializers.DB)
	VersionRouteController = routes.NewRouteVersionController(VersionController)

	server = gin.Default()
}

func main() {
	config, err := initializers.LoadConfig(".")
	if err != nil {
		log.Fatal("🚀 Could not load environment variables", err)
	}

	corsConfig := cors.DefaultConfig()
	corsConfig.AllowOrigins = []string{config.ClientOrigin}
	corsConfig.AllowCredentials = true

	server.Use(cors.New(corsConfig))

	router := server.Group("/api")
	router.GET("/healthchecker", func(ctx *gin.Context) {
		message := "Server is up and running"
		ctx.JSON(http.StatusOK, gin.H{"status": "success", "message": message})
	})

	// UserRouteController.UserRoute(router)
	AuthRouteController.AuthRoute(router)
	NavMenuRouteController.NavMenuRoute(router)
	MenuItemRouteController.MenuItemRoute(router)
	PengajuanRouteController.PengajuanRoute(router)
	OptMasterRouteController.OptMasterRoute(router)
	VersionRouteController.VersionRoute(router)

	log.Fatal(server.Run(":" + config.ServerPort))
}
