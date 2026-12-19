package main

import (
	"beer_board/auth"
	"beer_board/db"
	"beer_board/repo"
	"beer_board/routers"

	"github.com/gin-gonic/gin"
)

func main() {

	err := db.Migrate()
	if err != nil {
		panic(err)
	}

	database, err := db.DBConnection()
	if err != nil {
		panic(err)
	}
	router := gin.Default()
	recordRepo := repo.RecordRepository{
		DB: database,
	}
	sessiondRepo := repo.SessionRepo{
		DB: database,
	}
	userRepo := repo.UserRepository{
		DB: database,
	}

	authService := auth.AuthSerice {
		UserRepo: &userRepo,
		SessionRepo: &sessiondRepo,
	}

	recordRouters := routers.RecordRouter{
		RecordRepo: &recordRepo,
		AuthService: &authService,
	}
	
	userRouters := routers.UserRouter{
		UserRepo : &userRepo,
		AuthService: &authService,
	}

	router.StaticFile("/", "./web/index.html")
	router.Static("/web", "./web")

	router.GET("/records", recordRouters.GetAllRecords)
	router.POST("/records", recordRouters.CreateRecord)
	router.PUT("/records", recordRouters.RecordReceived)
	router.DELETE("/records", recordRouters.RecordDeleted)
	router.GET("/users", userRouters.GetAllUsers)
	router.POST("/users", userRouters.CreateUser)
	router.POST("/logout", userRouters.LogoutUser)
	router.POST("/login", userRouters.LoginUser)
	router.Run()
}
