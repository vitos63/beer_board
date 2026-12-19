package repo

import (
	"gorm.io/gorm"
	"beer_board/db"
	"github.com/alexedwards/argon2id"
)


type UserRepository struct {
	DB *gorm.DB
}

type UserSummary struct {
	ID       uint
	Username string
}

func (userRepo *UserRepository) SelectAllUsers() ([]UserSummary, error) {
	var users []UserSummary
	err := userRepo.DB.Model(&db.User{}).Select("id", "username").Order("username").Find(&users).Error
	return users, err
}

func (userdRepo *UserRepository) CreateUser(user *db.User) (*db.User, error){
	passwordHash, err := argon2id.CreateHash(user.PasswordHash, argon2id.DefaultParams)
	if err != nil {
		return nil, err
	}

	user.PasswordHash = passwordHash
	result := userdRepo.DB.Create(&user)
	if result.Error != nil {
		return nil, result.Error
	}
	return user, nil
}

func (userRepo *UserRepository) CheckUser(username string, password string) (db.User, error) {
	var user db.User
	err := userRepo.DB.Where("username = ?", username).First(&user)
	if err != nil {
		return user, err.Error
	}
	if flag, err := argon2id.ComparePasswordAndHash(password, user.PasswordHash); !flag || err!=nil {
		return user, err
	}
	return user, nil
}
