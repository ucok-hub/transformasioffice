package controllers

import (
	"appGO/models"
	"appGO/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type MenuItemController      struct {
	DB *gorm.DB
}

func NewMenuItemController(DB *gorm.DB) MenuItemController {
	return MenuItemController{DB}
}

func (pc *MenuItemController) FindMenuItem(ctx *gin.Context) {
	var MenuItem []models.MenuItem

	results := pc.DB.Preload("Children").Where("parent_id IS NULL").Find(&MenuItem)
	if results.Error != nil {
		utils.ResponseJson(ctx, http.StatusBadGateway, false, "Failed to fetch Menu", 0, nil, http.StatusBadGateway, results.Error.Error())
		return
	}

	utils.ResponseJson(ctx, http.StatusOK, true, "", len(MenuItem), MenuItem, 0, "")
}

func (pc *MenuItemController) FindMenuItemByRole(ctx *gin.Context) {
	var payload *models.ReqRoleAkses

	if err := ctx.ShouldBindJSON(&payload); err != nil {
		utils.ResponseJson(ctx, http.StatusBadRequest, false, "Invalid request payload", 0, nil, 0, err.Error())
		return
	}

	var roleAkses []models.RoleAkses
	if err := pc.DB.Where("kd_jabatan = ? AND kd_unit_org = ?", payload.KdJabatan, payload.KdUnitOrg).Find(&roleAkses).Error; err != nil {
		utils.ResponseJson(ctx, http.StatusInternalServerError, false, "Failed to fetch role_akses", 0, nil, http.StatusInternalServerError, err.Error())
		return
	}

	var roleKodeList []string
	for _, ra := range roleAkses {
		roleKodeList = append(roleKodeList, ra.RoleKode)
	}

	var roleMenus []models.RoleMenu
	if err := pc.DB.Where("kode IN ?", roleKodeList).Find(&roleMenus).Error; err != nil {
		utils.ResponseJson(ctx, http.StatusInternalServerError, false, "Failed to fetch role_menus", 0, nil, http.StatusInternalServerError, err.Error())
		return
	}

	roleAccessMap := make(map[uint]string)
	var menuIDs []uint
	for _, rm := range roleMenus {
		menuID := uint(rm.IdMenu)
		menuIDs = append(menuIDs, menuID)
		roleAccessMap[menuID] = rm.Keterangan
	}

	var menuItems []models.MenuItem
	if err := pc.DB.Preload("Children", func(db *gorm.DB) *gorm.DB {
		return db.Where("id IN ?", menuIDs)
	}).Where("id IN ?", menuIDs).
		Where("parent_id IS NULL").
		Find(&menuItems).Error; err != nil {
		utils.ResponseJson(ctx, http.StatusInternalServerError, false, "Failed to fetch menu items", 0, nil, http.StatusInternalServerError, err.Error())
		return
	}

	for i := range menuItems {
		if access, ok := roleAccessMap[menuItems[i].ID]; ok {
			menuItems[i].RoleMenu = access
		}
		for j := range menuItems[i].Children {
			child := &menuItems[i].Children[j]
			if access, ok := roleAccessMap[child.ID]; ok {
				child.RoleMenu = access
			}
		}
	}

	utils.ResponseJson(ctx, http.StatusOK, true, "", len(menuItems), menuItems, 0, "")
}
