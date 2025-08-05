package models

import (
	"time"

	"gorm.io/gorm"
)

type OptMaster struct {
	ID         int64   `gorm:"primaryKey;autoIncrement" json:"id"`
	Kode       string  `gorm:"type:varchar(255)" json:"kode"`
	Nama       string  `gorm:"type:varchar(255)" json:"nama"`
	Kondisi    string  `gorm:"type:text" json:"kondisi"`
	OptParent  int64   `gorm:"type:int4" json:"opt_parent"`
	OptOrder   int64   `gorm:"type:int4" json:"opt_order"`
	Keterangan string  `gorm:"type:varchar(255)" json:"keterangan"`
	CreatedBy  string  `gorm:"type:varchar(20)" json:"-"`
	UpdatedBy  *string `gorm:"type:varchar(20)" json:"-"`

	CreatedAt time.Time      `gorm:"autoCreateTime" json:"-"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime" json:"-"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type CreateOptMasterRequest struct {
	Kode       string `json:"kode"`
	Nama       string `json:"nama"`
	OptParent  int64  `json:"opt_parent"`
	OptOrder   int64  `json:"opt_order"`
	Keterangan string `json:"keterangan"`
}

type UpdateOptMasterRequest struct {
	Kode       string `json:"kode"`
	Nama       string `json:"nama"`
	OptParent  int64  `json:"opt_parent"`
	OptOrder   int64  `json:"opt_order"`
	Keterangan string `json:"keterangan"`
}

type ResponseOptMaster struct {
	ID         int64  `json:"id"`
	Kode       string `json:"kode"`
	Nama       string `json:"nama"`
	OptParent  int64  `json:"opt_parent"`
	OptOrder   int64  `json:"opt_order"`
	Keterangan string `json:"keterangan"`
}
