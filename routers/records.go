package routers

import (
	"beer_board/db"
	"beer_board/repo"
	"net/http"

	"github.com/gin-gonic/gin"
)

type RecordCreate struct {
	FromId uint `json:"from_id"`
	ToId uint `json:"to_id"`
}

type RecordRouter struct {
	RecordRepo *repo.RecordRepository
}

func (router *RecordRouter) GetAllRecords(ctx *gin.Context) {
	records, err := router.RecordRepo.SelectAllRecords()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, nil)
	}
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, nil)
	}
	ctx.JSON(http.StatusOK, records)
}

func (router *RecordRouter) CreateRecord(ctx *gin.Context) {
	var record RecordCreate
	
	if err := ctx.ShouldBindJSON(&record); err != nil {
		ctx.JSON(http.StatusBadRequest, nil)
	}

	recordModel := db.Record{
		FromId: record.FromId,
		ToId: record.ToId,
	}

	response, err := router.RecordRepo.CreateRecord(&recordModel)
	
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, nil)
	}

	ctx.JSON(http.StatusOK, response)
}
