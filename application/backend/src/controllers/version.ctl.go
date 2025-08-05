package controllers

import (
	"net/http"
	"strconv"

	"appGO/models"
	"appGO/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type VersionController struct {
	DB *gorm.DB
}

func NewVersionController(DB *gorm.DB) VersionController {
	return VersionController{DB}
}

func (pc *VersionController) FindVersion(ctx *gin.Context) {
	var page = ctx.DefaultQuery("page", "1")
	var limit = ctx.DefaultQuery("limit", "-1")

	intPage, _ := strconv.Atoi(page)
	intLimit, _ := strconv.Atoi(limit)
	offset := (intPage - 1) * intLimit

	var Version []models.Version
	query := pc.DB

	if intLimit > 0 {
		query = query.Limit(intLimit).Offset(offset)
	}

	results := query.Order("id desc").Find(&Version)
	if results.Error != nil {
		utils.ResponseJson(ctx, http.StatusBadGateway, false, "Failed to fetch Version", 0, nil, http.StatusBadGateway, results.Error.Error())
		return
	}

	utils.ResponseJson(ctx, http.StatusOK, true, "", len(Version), Version, 0, "")
}

func (pc *VersionController) FindLatestVersion(ctx *gin.Context) {
	var version models.Version

	results := pc.DB.Order("id desc").First(&version)
	if results.Error != nil {
		utils.ResponseJson(ctx, http.StatusBadGateway, false, "Failed to fetch latest Version", 0, nil, http.StatusBadGateway, results.Error.Error())
		return
	}

	utils.ResponseJson(ctx, http.StatusOK, true, "", 1, version, 0, "")
}
