package db

import (
	"time"
)

type Record struct {
	ID        uint `gorm:"autoIncrement"`
	FromId    uint
	ToId      uint
	CreatedAt time.Time
	Reason string
	Received bool
	From      User `gorm:"foreignKey:FromId"`
	To        User `gorm:"foreignKey:ToId"`
}

type User struct {
	ID           uint `gorm:"autoIncrement"`
	Username     string
	PasswordHash string `json:"-"`
	FromRecords  []Record `gorm:"foreignKey:FromId"`
	ToRecords    []Record `gorm:"foreignKey:ToId"`
}

type Session struct {
	Token string `gorm:"type:text"`
	Data []byte `gorm:"not null"`
}
