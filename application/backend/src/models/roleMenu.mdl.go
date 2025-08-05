package models

import (
	"time"

	"gorm.io/gorm"
)

type RoleMenu struct {
	ID         int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	Kode       string `gorm:"type:varchar(50)" json:"kode"`
	IdMenu     int64  `gorm:"type:int8" json:"id_menu"`
	Keterangan string `gorm:"type:varchar(250)" json:"keterangan"`
	CreatedBy  string `gorm:"type:varchar(20)" json:"-"`

	CreatedAt time.Time      `gorm:"autoCreateTime" json:"-"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime" json:"-"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
