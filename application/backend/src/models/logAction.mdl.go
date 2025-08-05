package models

import (
	"time"
)

type LogAction struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Module    string    `gorm:"type:varchar(50)" json:"module"`
	Action    string    `gorm:"type:varchar(50)" json:"action"`
	Nip       string    `gorm:"type:varchar(50)" json:"nip"`
	IdModule  string    `gorm:"type:varchar(50)" json:"id_module"`
	Timestamp time.Time `gorm:"type:timestamp" json:"time"`
}
