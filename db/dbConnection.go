package db

import (
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func DBConnection () (*gorm.DB, error){
	if err := godotenv.Load(); err != nil {
		panic(err)
	}
	db, err := gorm.Open(postgres.New(postgres.Config{
		DSN: os.Getenv("DSN"),
	}))
	if err != nil {
		return nil, err
	}
	return db, nil
}

func Migrate () error{
	db, err := DBConnection()
	if err != nil {
		return err
	}
	err = db.AutoMigrate(
		&User{},
		&Record{},
		&Session{},
	)
	if err != nil {
		return err
	}
	return nil
}