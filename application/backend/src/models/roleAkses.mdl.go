package models

import (
	"time"

	"gorm.io/gorm"
)

type RoleAkses struct {
	Id        int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	KdJabatan string `gorm:"type:varchar(50)" json:"kd_jabatan"`
	KdUnitOrg string `gorm:"type:varchar(50)" json:"kd_unit_org"`
	RoleKode  string `gorm:"type:varchar(50)" json:"role_kode"`
	RoleAkses string `gorm:"type:varchar(50)" json:"role_akses"`
	CreatedBy string `gorm:"type:varchar(20)" json:"-"`

	CreatedAt time.Time      `gorm:"autoCreateTime" json:"-"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime" json:"-"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
