package models

import (
	"encoding/json"
	"time"
)

type MenuItem struct {
	ID          uint       `gorm:"primaryKey" json:"-"`
	ParentID    *uint      `gorm:"index" json:"-"`
	Header      string     `gorm:"type:varchar(100)" json:"header"`
	Title       string     `gorm:"type:varchar(255);not null" json:"title"`
	Icon        string     `gorm:"type:varchar(100)" json:"icon"`
	BgColor     string     `gorm:"type:varchar(50)" json:"BgColor"`
	Disabled    bool       `gorm:"default:false" json:"disabled"`
	SubCaption  string     `gorm:"type:text" json:"subCaption"`
	Chip        string     `gorm:"type:varchar(100)" json:"chip"`
	ChipIcon    string     `gorm:"type:varchar(100)" json:"chipIcon"`
	ChipColor   string     `gorm:"type:varchar(50)" json:"chipColor"`
	ChipBgColor string     `gorm:"type:varchar(50)" json:"chipBgColor"`
	ChipVariant string     `gorm:"type:varchar(50)" json:"chipVariant"`
	To          string     `gorm:"type:text" json:"to"`
	Type        string     `gorm:"type:varchar(50)" json:"type"`
	Divider     bool       `gorm:"default:false" json:"divider"`
	Class       string     `gorm:"type:text" json:"class"`
	ExtraClass  string     `gorm:"type:text" json:"extraClass"`
	RoleMenu    string     `json:"role_menu"`
	Children    []MenuItem `gorm:"foreignKey:ParentID" json:"children"`
	CreatedAt   *time.Time `json:"-"`
	UpdatedAt   *time.Time `json:"-"`
}

func (m MenuItem) MarshalJSON() ([]byte, error) {
	type Alias MenuItem
	if m.Children == nil {
		m.Children = []MenuItem{}
	}
	return json.Marshal(&struct {
		*Alias
	}{
		Alias: (*Alias)(&m),
	})
}
