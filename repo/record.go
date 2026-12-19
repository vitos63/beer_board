package repo

import (
	"beer_board/db"
	"errors"

	"gorm.io/gorm"
)


type RecordRepository struct {
	DB *gorm.DB
}

func (recordRepo *RecordRepository) SelectAllRecords() ([]*db.Record, error){
	var records []*db.Record
	result := recordRepo.DB.Find(&records).Order("received DESC")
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

func (recordRepo *RecordRepository) MarkAsReceived(recordId, userId int) (error){
	var record db.Record
	result := recordRepo.DB.Where("id = ?", recordId).First(&record)
	if result.Error != nil {
		return  result.Error
	}

	if userId != int(record.FromId) && userId != int(record.ToId) {
		return  errors.New("You can't mark not yours beers")
	}
	return recordRepo.DB.Model(&record).Update("received", true).Error
} 


func (recordRepo *RecordRepository) DeleteRecord(recordId, userId int) (error){
	var record db.Record
	result := recordRepo.DB.Where("id = ?", recordId).First(&record)
	if result.Error != nil {
		return  result.Error
	}

	if userId != int(record.FromId) {
		return  errors.New("You can't delete not yours beer")
	}
	return recordRepo.DB.Delete(&record, recordId).Error
} 