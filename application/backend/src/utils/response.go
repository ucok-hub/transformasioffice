package utils

import (
	"encoding/json"
	"log"

	"github.com/gin-gonic/gin"
)

func ResponseJsonAbort(ctx *gin.Context, statushttp int, status bool, message string, count int, data interface{}, exceptionCode int, exceptionError string) {
	response := gin.H{
		"status":  status,
		"message": message,
		"count":   count,
		"data":    data,
		"exception": gin.H{
			"code":    exceptionCode,
			"message": exceptionError,
		},
	}

	ctx.AbortWithStatusJSON(statushttp, response)
}

func ResponseJson(ctx *gin.Context, statushttp int, status bool, message string, count int, data interface{}, exceptionCode int, exceptionError string) {
	response := gin.H{
		"status":  status,
		"message": message,
		"count":   count,
		"data":    data,
		"exception": gin.H{
			"code":    exceptionCode,
			"message": exceptionError,
		},
	}

	ctx.JSON(statushttp, response)
}

func Stringify(data interface{}) *string {
	str, _ := data.(string)
	return &str
}

func To_Json(data interface{}) string {
	jsonData, err := json.Marshal(data)
	if err != nil {
		log.Fatal(err)
	}
	return string(jsonData)
}
