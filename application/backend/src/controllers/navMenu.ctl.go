package controllers

import (
	"net/http"

	"appGO/models"
	"appGO/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type NavMenuController struct         {
	DB *gorm.DB
}

func NewNavMenuController(DB *gorm.DB) NavMenuController {
	return NavMenuController{DB}
}

func (pc *NavMenuController) FindNavMenu(ctx *gin.Context) {
	var payload *models.ReqRoleAkses
	var resultnav []models.ResultNav

	if err := ctx.ShouldBindJSON(&payload); err != nil {
		utils.ResponseJson(ctx, http.StatusBadRequest, false, "Invalid request payload", 0, nil, 0, err.Error())
		return
	}

	results := pc.DB.Table("role_akses").
		Select("nav_menus.menu, nav_menus.judul, nav_menus.jenis, nav_menus.sub_menu, nav_menus.icon, nav_menus.link_path || '-' || role_akses.role_akses as link_path").
		Joins("left join role_menus on role_akses.role_kode=role_menus.kode").
		Joins("left join nav_menus on role_menus.id_menu=nav_menus.id").
		Where("role_akses.kd_jabatan = ?", payload.KdJabatan).
		Where("role_akses.kd_unit_org = ?", payload.KdUnitOrg).
		Order("nav_menus.order_id").
		Scan(&resultnav)

	if results.Error != nil {
		utils.ResponseJson(ctx, http.StatusBadGateway, false, "Failed to fetch NavMenu", 0, nil, 0, results.Error.Error())
		return
	}

	if len(resultnav) == 0 {
		utils.ResponseJson(ctx, http.StatusBadGateway, false, "Anda tidak memiliki akses ke aplikasi", 0, nil, 0, "")
		return
	}

	utils.ResponseJson(ctx, http.StatusOK, true, "", len(resultnav), resultnav, 0, "")
}
