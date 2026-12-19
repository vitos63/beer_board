package routers

import (
	"beer_board/auth"
	"beer_board/db"
	"beer_board/repo"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserCreate struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type UserLogin struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type UserRouter struct {
	UserRepo *repo.UserRepository
	AuthService *auth.AuthSerice
}

func (router *UserRouter) GetAllUsers(ctx *gin.Context) {
	users, err := router.UserRepo.SelectAllUsers()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, nil)
		return
	}
	ctx.JSON(http.StatusOK, users)
}

func (router *UserRouter) CreateUser(ctx *gin.Context) {
	var user UserCreate
	if err := ctx.ShouldBindJSON(&user); err != nil {
		ctx.JSON(http.StatusBadRequest, err)
		return
	}
	userModel := db.User {
		Username: user.Username,
		PasswordHash: user.Password,
	}
	response, err := router.UserRepo.CreateUser(&userModel)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, err)
		return
	}
	ctx.JSON(http.StatusOK, response)
}

func (router *UserRouter) LoginUser(ctx *gin.Context) {
	var user UserLogin
	if err := ctx.ShouldBindJSON(&user); err != nil {
		ctx.JSON(http.StatusBadRequest, err)
		return
	}
	token, err := router.AuthService.Login(user.Username, user.Password)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, err)
		return
	}
	ctx.Header("Bearer-Token", token)
	ctx.JSON(http.StatusOK, "Welcome")
}

func (router *UserRouter) LogoutUser(ctx *gin.Context) {
	token := ctx.Request.Header.Get("Bearer-Token")
	err := router.AuthService.Logout(token)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, err)
		return
	}
	ctx.JSON(http.StatusOK, "Bye")
}
