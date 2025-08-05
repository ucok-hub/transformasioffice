package models

import (
	"time"

	"gorm.io/gorm"
)

type NavMenu struct {
	ID        int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	Menu      string `gorm:"type:varchar(255)" json:"menu"`
	Jenis     string `gorm:"type:varchar(255)" json:"jenis"`
	SubMenu   string `gorm:"type:varchar(255)" json:"sub_menu"`
	Judul     string `gorm:"type:varchar(50)" json:"judul"`
	Icon      string `gorm:"type:varchar(255)" json:"icon"`
	LinkPath  string `gorm:"type:varchar(255)" json:"link_path"`
	OrderId   int64  `gorm:"type:int4" json:"order_id"`
	CreatedBy string `gorm:"type:varchar(20)" json:"-"`

	CreatedAt time.Time      `gorm:"autoCreateTime" json:"-"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime" json:"-"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type ResultNav struct {
	Menu     string `json:"menu"`
	Jenis    string `json:"jenis"`
	SubMenu  string `json:"sub_menu"`
	Judul    string `json:"judul"`
	Icon     string `json:"icon"`
	LinkPath string `json:"link_path"`
}

type ReqRoleAkses struct {
	KdJabatan string `json:"kd_jabatan"`
	KdUnitOrg string `json:"kd_unit_org"`
}
