package models

import (
	"time"

	"gorm.io/gorm"
)

type AppSecret struct {
	ID        int64   `gorm:"primaryKey;autoIncrement" json:"id"`
	App       string  `gorm:"type:varchar(255);not null" json:"app"`
	SecretKey string  `gorm:"type:varchar(255);not null" json:"secret_key" default:"encode(gen_random_bytes(16), 'hex')"`
	Status    bool    `gorm:"type:bool;default:true" json:"status"`
	CreatedBy string  `gorm:"type:varchar(20)" json:"-"`
	UpdatedBy *string `gorm:"type:varchar(20)" json:"-"`

	CreatedAt time.Time      `gorm:"autoCreateTime" json:"-"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime" json:"-"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
