package controllers
fmt.Println("debug")
import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"appGO/initializers"
	"appGO/models"
	"appGO/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AuthController struct {
	DB *gorm.DB
}

func NewAuthController(DB *gorm.DB) AuthController {
	return AuthController{DB}
}

func (ac *AuthController) PasetoLogin(ctx *gin.Context) {
	config, _ := initializers.LoadConfig("")

	payload := models.UserPasetoPayload{
		Nip: "1234567890",
	}

	access_token, err := utils.CreatePasetoToken(config.AccessTokenMaxAge, &payload, config.SecretKey)
	if err != nil {
		utils.ResponseJson(ctx, http.StatusBadRequest, false, "Something went wrong", 0, nil, http.StatusBadRequest, err.Error())
		return
	}

	// refresh_token, err := utils.CreatePasetoToken(config.RefreshTokenMaxAge, &payload, config.SecretKeyRefresh)
	// if err != nil {
	// 	utils.ResponseJson(ctx, http.StatusBadRequest, false, "Invalid request payload", 0, nil, http.StatusBadRequest, err.Error())
	// 	return
	// }

	if strings.HasPrefix(access_token, "v2.local.") {
		access_token = strings.Replace(access_token, "v2.local.", "", 1)
	}

	// ctx.SetCookie("refresh_token", refresh_token, config.RefreshTokenMaxAge, "/", "", false, true)
	ctx.Writer.Header().Set("token-x-access", access_token)
	utils.ResponseJson(ctx, http.StatusOK, true, "Token Created", 1, nil, 0, "")
}

func (ac *AuthController) PasetoRegister(ctx *gin.Context) {
	token_app := ctx.Request.Header.Get("token-x-app")

	if token_app == "" {
		utils.ResponseJson(ctx, http.StatusBadRequest, false, "Invalid request payload", 0, nil, http.StatusBadRequest, "Token app is empty")
		return
	}

	result := ac.DB.Where("secret_key = ?", token_app).First(&models.AppSecret{})

	if result.Error != nil {
		utils.ResponseJson(ctx, http.StatusBadRequest, false, "App not found", 0, nil, http.StatusBadRequest, result.Error.Error())
		return
	}

	var payload models.UserPasetoPayload

	if err := ctx.ShouldBindJSON(&payload); err != nil {
		utils.ResponseJson(ctx, http.StatusBadRequest, false, "Invalid request payload", 0, nil, http.StatusBadRequest, err.Error())
		return
	}

	config, _ := initializers.LoadConfig("")

	access_token, err := utils.CreatePasetoToken(config.AccessTokenMaxAge, &payload, config.SecretKey)
	if err != nil {
		utils.ResponseJson(ctx, http.StatusBadRequest, false, "Something went wrong", 0, nil, http.StatusBadRequest, err.Error())
		return
	}

	if strings.HasPrefix(access_token, "v2.local.") {
		access_token = strings.Replace(access_token, "v2.local.", "", 1)
	}

	ctx.Writer.Header().Set("token-x-access", access_token)
	utils.ResponseJson(ctx, http.StatusOK, true, "Token Created", 1, nil, 0, "")
}

// SignUp User

func (ac *AuthController) SignUpUser(ctx *gin.Context) {
	var payload *models.SignUpInput

	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"status": "fail", "message": err.Error()})
		return
	}

	if payload.Password != payload.PasswordConfirm {
		ctx.JSON(http.StatusBadRequest, gin.H{"status": "fail", "message": "Passwords do not match"})
		return
	}

	hashedPassword, err := utils.HashPassword(payload.Password)
	if err != nil {
		ctx.JSON(http.StatusBadGateway, gin.H{"status": "error", "message": err.Error()})
		return
	}

	now := time.Now()
	newUser := models.User{
		Name:      payload.Name,
		Email:     strings.ToLower(payload.Email),
		Password:  hashedPassword,
		Role:      "user",
		CreatedAt: now,
		UpdatedAt: now,
	}

	result := ac.DB.Create(&newUser)

	if result.Error != nil && strings.Contains(result.Error.Error(), "duplicate key value violates unique") {
		ctx.JSON(http.StatusConflict, gin.H{"status": "fail", "message": "User with that email already exists"})
		return
	} else if result.Error != nil {
		ctx.JSON(http.StatusBadGateway, gin.H{"status": "error", "message": "Something bad happened"})
		return
	}

	userResponse := &models.UserResponse{
		ID:        newUser.ID,
		Name:      newUser.Name,
		Email:     newUser.Email,
		Role:      newUser.Role,
		CreatedAt: newUser.CreatedAt,
		UpdatedAt: newUser.UpdatedAt,
	}
	ctx.JSON(http.StatusCreated, gin.H{"status": "success", "data": gin.H{"user": userResponse}})
}

func (ac *AuthController) SignInUser(ctx *gin.Context) {

	var payload *models.SignInInput

	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"status": "fail", "message": err.Error()})
		return
	}

	var user models.User
	result := ac.DB.First(&user, "email = ?", strings.ToLower(payload.Email))
	if result.Error != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"status": "fail", "message": "Invalid email or Password"})
		return
	}

	if err := utils.VerifyPassword(user.Password, payload.Password); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"status": "fail", "message": "Invalid email or Password"})
		return
	}

	config, _ := initializers.LoadConfig(".")

	// Generate Tokens

	UserPayload := &models.UserJwtPayload{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Role:  user.Role,
	}
	access_token, err := utils.CreateToken(config.AccessTokenExpiresIn, UserPayload, config.AccessTokenPrivateKey)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"status": "fail", "message": err.Error()})
		return
	}

	refresh_token, err := utils.CreateToken(config.RefreshTokenExpiresIn, UserPayload, config.RefreshTokenPrivateKey)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"status": "fail", "message": err.Error()})
		return
	}

	ctx.SetCookie("access_token", access_token, config.AccessTokenMaxAge*60, "/", "localhost", false, true)
	ctx.SetCookie("refresh_token", refresh_token, config.RefreshTokenMaxAge*60, "/", "localhost", false, true)
	ctx.SetCookie("logged_in", "true", config.AccessTokenMaxAge*60, "/", "localhost", false, false)

	ctx.JSON(http.StatusOK, gin.H{"status": "success", "access_token": access_token, "refresh_token": refresh_token})
}

// Refresh Access Token
func (ac *AuthController) RefreshAccessToken(ctx *gin.Context) {
	message := "could not refresh access token"

	cookie, err := ctx.Cookie("refresh_token")

	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"status": "fail", "message": message})
		return
	}

	config, _ := initializers.LoadConfig(".")

	sub, err := utils.ValidateToken(cookie, config.RefreshTokenPublicKey)
	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"status": "fail", "message": err.Error()})
		return
	}

	var user models.User
	result := ac.DB.First(&user, "id = ?", fmt.Sprint(sub))
	if result.Error != nil {
		ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"status": "fail", "message": "the user belonging to this token no logger exists"})
		return
	}

	UserPayload := &models.UserJwtPayload{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Role:  user.Role,
	}

	access_token, err := utils.CreateToken(config.AccessTokenExpiresIn, UserPayload, config.AccessTokenPrivateKey)
	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"status": "fail", "message": err.Error()})
		return
	}

	ctx.SetCookie("access_token", access_token, config.AccessTokenMaxAge*60, "/", "localhost", false, true)
	ctx.SetCookie("logged_in", "true", config.AccessTokenMaxAge*60, "/", "localhost", false, false)

	ctx.JSON(http.StatusOK, gin.H{"status": "success", "access_token": access_token})
}

func (ac *AuthController) LogoutUser(ctx *gin.Context) {
	ctx.SetCookie("access_token", "", -1, "/", "localhost", false, true)
	ctx.SetCookie("refresh_token", "", -1, "/", "localhost", false, true)
	ctx.SetCookie("logged_in", "", -1, "/", "localhost", false, false)

	ctx.JSON(http.StatusOK, gin.H{"status": "success"})
}
