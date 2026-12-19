package repo

import (
	"gorm.io/gorm"
	"beer_board/db"
)


type RecordRepository struct {
	DB *gorm.DB
}

func (recordRepo *RecordRepository) SelectAllRecords() ([]*db.Record, error){
	var records []*db.Record
	result := recordRepo.DB.Find(&records)
	if result.Error != nil {
		return nil, result.Error
	}
	return records, nil
}

func (recordRepo *RecordRepository) CreateRecord(record *db.Record) (*db.Record, error){
	result := recordRepo.DB.Create(&record)
	if result.Error != nil {
		return nil, result.Error
	}
	return record, nil
}