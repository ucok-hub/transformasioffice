package middleware

import (
	"net/http"
	"strings"

	"appGO/initializers"
	"appGO/models"
	"appGO/utils"

	"github.com/gin-gonic/gin"
)

func CheckPaseto() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var access_token string
		// cookie, err := ctx.Cookie("access_token")

		authorizationHeader := ctx.Request.Header.Get("Authorization")
		fields := strings.Fields(authorizationHeader)

		if len(fields) > 1 && fields[0] == "Bearer" {
			access_token = fields[1]
			// } else if err == nil {
			// 	access_token = cookie
		}

		if access_token == "" {
			utils.ResponseJsonAbort(ctx, http.StatusUnauthorized, false, "", 0, nil, http.StatusUnauthorized, "You are not logged in")
			return
		}

		access_token = "v2.local." + access_token

		config, _ := initializers.LoadConfig(".")
		nip, err := utils.ValidatePasetoToken(access_token, config.SecretKey)
		if err != nil {
			utils.ResponseJsonAbort(ctx, http.StatusUnauthorized, false, "", 0, nil, http.StatusUnauthorized, err.Error())
			return
		}

		user := models.UserPasetoPayload{Nip: nip}

		ctx.Set("currentUser", user)
		ctx.Next()
	}
}
