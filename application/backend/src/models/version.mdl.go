package models

import (
	"time"

	"gorm.io/gorm"
)

type Version struct {
	ID         int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Versi      string    `gorm:"type:varchar(20);not null" json:"versi"`
	Keterangan string    `gorm:"type:text" json:"keterangan"`
	Tanggal    time.Time `gorm:"type:date" json:"-"`
	CreatedBy  string    `gorm:"type:varchar(20)" json:"-"`
	UpdatedBy  *string   `gorm:"type:varchar(20)" json:"-"`

	CreatedAt time.Time      `gorm:"autoCreateTime" json:"-"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime" json:"-"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	FormatTanggal string `gorm:"-" json:"tanggal"`
}

func (pc *Version) AfterFind(tx *gorm.DB) (err error) {
	pc.FormatTanggal = pc.Tanggal.Format("02-01-2006")
	return
}
