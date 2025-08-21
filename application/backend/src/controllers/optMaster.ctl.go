package controllers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"appGO/models"
	"appGO/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type OptMasterController struct {
	DB *gorm.DB
}
// aslkdjaslkdjaslkdj
func NewOptMasterController(DB *gorm.DB) OptMasterController {
	return OptMasterController{DB}
}

func (pc *OptMasterController) CreateOptMaster(ctx *gin.Context) {
	user := ctx.MustGet("currentUser").(models.UserPasetoPayload)
	var payload *models.CreateOptMasterRequest

	if err := ctx.ShouldBindJSON(&payload); err != nil {
		utils.ResponseJson(ctx, http.StatusBadRequest, false, "Invalid request payload", 0, nil, http.StatusBadRequest, err.Error())
		return
	}

	requiredFields := map[string]string{
		"kode": payload.Kode,
		"nama": payload.Nama,
	}

	if payload.OptParent == 0 {
		requiredFields["opt_parent"] = ""
	}

	for fieldName, value := range requiredFields {
		if value == "" {
			utils.ResponseJson(ctx, http.StatusBadRequest, false, fieldName+" cannot be empty", 0, nil, http.StatusBadRequest, fieldName+" cannot be empty")
			return
		}
	}
	  // yes, console.log() is a side effect

	now := time.Now()

	newOptMaster := models.OptMaster{
		Kode:       payload.Kode,
		Nama:       payload.Nama,
		OptParent:  payload.OptParent,
		OptOrder:   payload.OptOrder,
		Keterangan: payload.Keterangan,
		CreatedBy:  user.Nip,
	}

	result := pc.DB.Create(&newOptMaster)
	if result.Error != nil {
		if strings.Contains(result.Error.Error(), "duplicate key") {
			utils.ResponseJson(ctx, http.StatusConflict, false, "OptMaster with that title already exists", 0, nil, http.StatusConflict, result.Error.Error())
			return
		}

		utils.ResponseJson(ctx, http.StatusBadGateway, false, "Error", 0, nil, http.StatusBadGateway, result.Error.Error())
		return
	}

	pc.DB.Create(&models.LogAction{
		Module:    "OptMaster",
		Action:    "CREATE",
		Nip:       user.Nip,
		IdModule:  strconv.FormatInt(newOptMaster.ID, 10),
		Timestamp: now,
	})

	var OptMaster []models.OptMaster
	results := pc.DB.Order("kode ASC, opt_order ASC").Limit(10).Find(&OptMaster)
	if results.Error != nil {
		utils.ResponseJson(ctx, http.StatusNotFound, false, "No OptMaster with that title exists", 0, nil, http.StatusNotFound, results.Error.Error())
		return
	}

	utils.ResponseJson(ctx, http.StatusCreated, true, "OptMaster created successfully", 0, OptMaster, 0, "")
}

func (pc *OptMasterController) UpdateOptMaster(ctx *gin.Context) {
	OptMasterId := ctx.Param("Id")
	user := ctx.MustGet("currentUser").(models.UserPasetoPayload)

	var payload *models.UpdateOptMasterRequest
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		utils.ResponseJson(ctx, http.StatusBadRequest, false, "Invalid request payload", 0, nil, http.StatusBadRequest, err.Error())
		return
	}

	requiredFields := map[string]string{
		"kode": payload.Kode,
		"nama": payload.Nama,
	}

	if payload.OptParent == 0 {
		requiredFields["opt_parent"] = ""
	}

	for fieldName, value := range requiredFields {
		if value == "" {
			utils.ResponseJson(ctx, http.StatusBadRequest, false, fieldName+" cannot be empty", 0, nil, http.StatusBadRequest, fieldName+" cannot be empty")
			return
		}
	}

	var updatedOptMaster models.OptMaster
	result := pc.DB.First(&updatedOptMaster, "id = ?", OptMasterId)
	if result.Error != nil {
		utils.ResponseJson(ctx, http.StatusNotFound, false, "No OptMaster with that title exists", 0, nil, 0, result.Error.Error())
		return
	}
	now := time.Now()
	OptMasterToUpdate := models.OptMaster{
		Kode:       payload.Kode,
		Nama:       payload.Nama,
		OptParent:  payload.OptParent,
		OptOrder:   payload.OptOrder,
		Keterangan: payload.Keterangan,
		UpdatedBy:  &user.Nip,
	}

	result = pc.DB.Model(&updatedOptMaster).Updates(OptMasterToUpdate)

	if result.Error != nil {
		utils.ResponseJson(ctx, http.StatusBadGateway, false, "Failed to update OptMaster", 0, nil, http.StatusBadGateway, result.Error.Error())
		return
	}

	pc.DB.Create(&models.LogAction{
		Module:    "OptMaster",
		Action:    "UPDATE",
		Nip:       user.Nip,
		IdModule:  OptMasterId,
		Timestamp: now,
	})

	var OptMaster []models.OptMaster
	results := pc.DB.Order("kode ASC, opt_order ASC").Limit(10).Find(&OptMaster)
	if results.Error != nil {
		utils.ResponseJson(ctx, http.StatusNotFound, false, "No OptMaster with that title exists", 0, nil, http.StatusNotFound, results.Error.Error())
		return
	}

	utils.ResponseJson(ctx, http.StatusOK, true, "OptMaster updated successfully", 0, OptMaster, 0, "")
}

func (pc *OptMasterController) FindOptMasterById(ctx *gin.Context) {
	OptMasterId := ctx.Param("Id")

	var OptMaster models.OptMaster
	result := pc.DB.First(&OptMaster, "id = ?", OptMasterId)
	if result.Error != nil {
		utils.ResponseJson(ctx, http.StatusNotFound, false, "No OptMaster with that title exists", 0, nil, http.StatusNotFound, result.Error.Error())
		return
	}

	utils.ResponseJson(ctx, http.StatusOK, true, "", 1, OptMaster, 0, "")
}

func (pc *OptMasterController) FindOptMaster(ctx *gin.Context) {
	var page = ctx.DefaultQuery("page", "1")
	var limit = ctx.DefaultQuery("limit", "-1")
	var search = ctx.DefaultQuery("search", "")

	intPage, _ := strconv.Atoi(page)
	intLimit, _ := strconv.Atoi(limit)
	offset := (intPage - 1) * intLimit

	var OptMaster []models.OptMaster
	query := pc.DB

	if intLimit > 0 {
		query = query.Limit(intLimit).Offset(offset)
	}

	if search != "" {
		query = query.Where("kode = ?", search)
	}

	results := query.Order("kode ASC, opt_order ASC").Find(&OptMaster)
	if results.Error != nil {
		utils.ResponseJson(ctx, http.StatusBadGateway, false, "Failed to fetch OptMaster", 0, nil, http.StatusBadGateway, results.Error.Error())
		return
	}

	utils.ResponseJson(ctx, http.StatusOK, true, "", len(OptMaster), OptMaster, 0, "")
}

func (pc *OptMasterController) DeleteOptMaster(ctx *gin.Context) {
	OptMasterId := ctx.Param("Id")

	user := ctx.MustGet("currentUser").(models.UserPasetoPayload)

	var selectOptMaster models.OptMaster
	resultz := pc.DB.First(&selectOptMaster, "id = ?", OptMasterId)
	if resultz.Error != nil {
		utils.ResponseJson(ctx, http.StatusNotFound, false, "No OptMaster with that title exists", 0, nil, http.StatusNotFound, resultz.Error.Error())
		return
	}

	result := pc.DB.Delete(&selectOptMaster)
	if result.Error != nil {
		utils.ResponseJson(ctx, http.StatusBadGateway, false, "Failed to delete OptMaster", 0, nil, http.StatusBadGateway, result.Error.Error())
		return
	}

	now := time.Now()
	pc.DB.Create(&models.LogAction{
		Module:    "OptMaster",
		Action:    "DELETE",
		Nip:       user.Nip,
		IdModule:  OptMasterId,
		Timestamp: now,
	})

	var OptMaster []models.OptMaster
	results := pc.DB.Order("kode ASC, opt_order ASC").Limit(10).Find(&OptMaster)
	if results.Error != nil {
		utils.ResponseJson(ctx, http.StatusNotFound, false, "No OptMaster with that title exists", 0, nil, http.StatusNotFound, results.Error.Error())
		return
	}

	utils.ResponseJson(ctx, http.StatusOK, true, "OptMaster deleted successfully", len(OptMaster), OptMaster, 0, "")
}
