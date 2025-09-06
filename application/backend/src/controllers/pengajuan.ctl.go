package controllers

import (
	"appGO/utils"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"appGO/models"
)

type PengajuanController struct {
	DB  *gorm.DB
	DB2 *gorm.DB
}

func NewPengajuanController(DB *gorm.DB, DB2 *gorm.DB) PengajuanController {
	return PengajuanController{DB, DB2}
}

func (pc *PengajuanController) CreatePengajuan(ctx *gin.Context) {
	user := ctx.MustGet("currentUser").(models.UserPasetoPayload)
	var payload *models.ToInitiative

	if err := ctx.ShouldBindJSON(&payload); err != nil {
		utils.ResponseJson(ctx, http.StatusBadRequest, false, "Invalid request payload", 0, nil, http.StatusBadRequest, err.Error())
		return
	}

	requiredFields := map[string]string{
		"Cost Center":    *payload.CostCenter,
		"Kode Jabatan":   payload.KdJabatan,
		"Kode Unit":      payload.KdUnitOrg,
		"Nip":            payload.Nip,
		"Nama Pemohon":   payload.ApplicantName,
		"Unit Pemohon":   payload.ApplicantUnit,
		"Posisi Pemohon": payload.ApplicantPosition,
		"Nama Inisiatif": payload.Name,
		"Deskripsi":      payload.Description,
		"Latar Belakang": payload.Background,
	}

	for fieldName, value := range requiredFields {
		if value == "" {
			utils.ResponseJson(ctx, http.StatusBadRequest, false, fieldName+" tidak boleh kosong", 0, nil, http.StatusBadRequest, fieldName+" tidak boleh kosong")
			return
		}
	}

	now := time.Now()

	// tanggal, errTgl := time.Parse("2-1-2006", payload.Tanggal)
	// if errTgl != nil {
	// 	utils.ResponseJson(ctx, http.StatusBadRequest, false, "Invalid date format : Tanggal Akta Pendirian", 0, nil, http.StatusBadRequest, errTgl.Error())
	// 	return
	// }

	newPengajuan := models.ToInitiative{
		IDEntitas:         payload.IDEntitas,
		Entitas:           payload.Entitas,
		CostCenter:        payload.CostCenter,
		KdJabatan:         payload.KdJabatan,
		KdUnitOrg:         payload.KdUnitOrg,
		Nip:               payload.Nip,
		ApplicantName:     payload.ApplicantName,
		ApplicantUnit:     payload.ApplicantUnit,
		ApplicantPosition: payload.ApplicantPosition,
		Name:              payload.Name,
		Description:       payload.Description,
		Background:        payload.Background,
		Status:            payload.Status,
		Stage:             payload.Stage,
		KodeOpt:           payload.KodeOpt,
	}

	result := pc.DB.Create(&newPengajuan)
	if result.Error != nil {
		if strings.Contains(result.Error.Error(), "duplicate key") {
			utils.ResponseJson(ctx, http.StatusConflict, false, "Pengajuan with that title already exists", 0, nil, http.StatusConflict, result.Error.Error())
			return
		}

		utils.ResponseJson(ctx, http.StatusBadGateway, false, "Error", 0, nil, http.StatusBadGateway, result.Error.Error())
		return
	}

	// result := pc.DB.Create(&newPengajuan)
	// if result.Error != nil {
	// 	if strings.Contains(result.Error.Error(), "duplicate key") {
	// 		utils.ResponseJson(ctx, http.StatusConflict, false, "Pengajuan with that title already exists", 0, nil, http.StatusConflict, result.Error.Error())
	// 		return
	// 	}

	// 	utils.ResponseJson(ctx, http.StatusBadGateway, false, "Error", 0, nil, http.StatusBadGateway, result.Error.Error())
	// 	return
	// }

	pc.DB.Create(&models.LogAction{
		Module:    "Pengajuan",
		Action:    "CREATE",
		Nip:       user.Nip,
		IdModule:  strconv.FormatInt(newPengajuan.ID, 10),
		Timestamp: now,
	})

	var matrix_app []models.ToApprovalMatrix
	result = pc.DB.Table("to_approval_matrices as ma").
		Where("ma.kode_opt = ?", payload.KodeOpt).
		Order("LvlApproval ASC").
		Scan(&matrix_app)
	if result.Error != nil {
		matrix_app = nil
	}

	for _, k := range matrix_app {
		baseURL := "https://hcms.wika.co.id/apiwika"
		params := url.Values{}
		params.Add("method", "get_pegawai")
		params.Add("key", "uSe6nOKs")
		params.Add("client", "km")
		params.Add("mode_url", "AND")
		if k.KodeJabatan != "" {
			params.Add("kd_jabatan", k.KodeJabatan)
			params.Add("cost_center", *payload.CostCenter)
		}
		if k.KodePosisi != "" {
			params.Add("kd_posisi", k.KodePosisi)
		}
		if k.KodeFungsiBidang != "" {
			params.Add("kd_fungsi_bidang", k.KodeFungsiBidang)
		}
		if k.KodeKantor != "" {
			params.Add("kd_kantor", k.KodeKantor)
		}

		finalURL := baseURL + "?" + params.Encode()

		resp, err := http.Get(finalURL)
		if err != nil {
			panic(err)
		}
		defer resp.Body.Close()

		body, _ := io.ReadAll(resp.Body)

		var result models.Response
		if err := json.Unmarshal(body, &result); err != nil {
			panic(err)
		}

		// Ambil data pertama
		if len(result.Data) > 0 {
			newStatus := models.ToStatusInitiative{
				Nip:          result.Data[0].Nip,
				Nama:         result.Data[0].NmPeg,
				Email:        result.Data[0].Email,
				Jabatan:      result.Data[0].NmJabatan,
				Sebagai:      "",
				LvlApproval:  k.LvlApproval,
				OptApproval:  k.OptApproval,
				IDInitiative: uint(newPengajuan.ID),
			}
			resultz := pc.DB.Create(&newStatus)
			if resultz.Error != nil {

				utils.ResponseJson(ctx, http.StatusBadGateway, false, "Error", 0, nil, http.StatusBadGateway, resultz.Error.Error())
				return
			}
		}

	}

	var Pengajuan []models.ToInitiative
	resultz := pc.DB.Find(&Pengajuan)
	if resultz.Error != nil {
		utils.ResponseJson(ctx, http.StatusNotFound, false, "No Pengajuan with that title exists", 0, nil, http.StatusNotFound, resultz.Error.Error())
		return
	}

	utils.ResponseJson(ctx, http.StatusCreated, true, "Pengajuan created successfully", 0, Pengajuan, 0, "")
}
