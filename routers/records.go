package routers

import (
	"beer_board/auth"
	"beer_board/db"
	"beer_board/repo"
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
)

type RecordCreate struct {
	ToId uint `json:"to_id"`
}

type RecordRouter struct {
	RecordRepo *repo.RecordRepository
	AuthService *auth.AuthSerice
}

type SessionData struct {
    UserID uint `json:"userID"`
}

func (router *RecordRouter) GetAllRecords(ctx *gin.Context) {
	records, err := router.RecordRepo.SelectAllRecords()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, nil)
		return
	}
	ctx.JSON(http.StatusOK, records)
}

func (router *RecordRouter) CreateRecord(ctx *gin.Context) {
	var record RecordCreate
	token := ctx.Request.Header.Get("Bearer-Token")
	data, err := router.AuthService.ValidateSession(token)
	var sessionData SessionData

	if err != nil {
		ctx.JSON(http.StatusUnauthorized, err)
		return
	}
	
	if err := ctx.ShouldBindJSON(&record); err != nil {
		ctx.JSON(http.StatusBadRequest, nil)
		return
	}

	err = json.Unmarshal(data, &sessionData)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, err)
		return
	}

	recordModel := db.Record{
		FromId: sessionData.UserID,
		ToId: record.ToId,
	}

	response, err := router.RecordRepo.CreateRecord(&recordModel)
	
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, nil)
		return
	}

	ctx.JSON(http.StatusOK, response)
}
