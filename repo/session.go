package repo

import (
	"beer_board/db"

	"gorm.io/gorm"
)

type SessionRepo struct {
	DB *gorm.DB
}

func (repo *SessionRepo) CreateToken (token string, data []byte) error {
	session := db.Session{
		Token: token,
		Data: data,
	}
	err := repo.DB.Create(session).Error
	if err != nil {
		return err
	}
	return nil

}

func (repo *SessionRepo) ValidateToken (token string) (bool, error) {
	var session db.Session
	err := repo.DB.Where("token = ?", token).First(&session).Error
	if err != nil {
		return false, err
	}
	
	if session.Token != token {
		return false, nil
	}
	return true, nil
}

func (repo *SessionRepo) DeleteToken (token string) error {
	err := repo.DB.Table("sessions").Where("token = ?", token).Delete(&db.Session{})
	if err.Error != nil {
		return err.Error
	}

	return nil
}