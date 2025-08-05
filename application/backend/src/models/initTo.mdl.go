package models

import (
	"time"
)

// type Role struct {
// 	ID        uint   `gorm:"primaryKey"`
// 	Name      string `gorm:"uniqueIndex;not null"` // User, TO, Admin, Super Admin
// 	CreatedAt time.Time
// }

type ToEntitas struct {
	ID        uint   `gorm:"primaryKey"`
	Name      string `gorm:"not null"` // Fungsi/ Operasi
	CreatedAt time.Time
}

type ToStage struct {
	ID        uint   `gorm:"primaryKey"`
	Name      string `gorm:"not null"` // L0, L1, L2, L3
	CreatedAt time.Time
}

type ToApprovalRole struct {
	ID        uint   `gorm:"primaryKey"`
	Name      string `gorm:"not null"` // Penyetuju / Verifikator / Penyetuju Pemohon
	Level     int8   `gorm:"not null"`
	CreatedAt time.Time
}

type ToApprovalMatrix struct {
	ID               uint           `gorm:"primaryKey"`
	IDStage          uint           `gorm:"not null"` // L0, L1, L2, L3
	Stage            ToStage        `gorm:"foreignKey:IDStage"`
	IDApprovalRole   uint           `gorm:"not null"` // Penyetuju / Verifikator / Penyetuju Pemohon
	ApprovalRole     ToApprovalRole `gorm:"foreignKey:IDApprovalRole"`
	IDEntitas        uint           `gorm:"not null"` // Unit Kerja
	Entitas          ToEntitas      `gorm:"foreignKey:IDEntitas"`
	KodeJabatan      string         `gorm:"type:varchar(10)" json:"kode_jabatan"`
	CostCenter       string         `gorm:"type:varchar(10)" json:"cost_center"`
	KodePosisi       string         `gorm:"type:varchar(10)" json:"kode_posisi"`
	KodeKantor       string         `gorm:"type:varchar(10)" json:"kode_kantor"`
	KodeFungsiBidang string         `gorm:"type:varchar(10)" json:"kode_fungsi_bidang"`
	LvlApproval      int8           `gorm:"type:int8" json:"lvl_approval"`
	OptApproval      string         `gorm:"type:varchar(10)" json:"opt_approval"`

	CreatedAt time.Time
}

type ToImpactAnalysis struct {
	ID             uint   `gorm:"primaryKey"`
	ImpactAnalysis string `gorm:"type:text;not null"`
	CreatedAt      time.Time
}

type ToImpactMeasurement struct {
	ID        uint   `gorm:"primaryKey"`
	Method    string `gorm:"type:text;not null"`
	CreatedAt time.Time
}

type ToInitiative struct { //L0
	ID                int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	IDEntitas         uint      `gorm:"not null" json:"id_entitas"`
	Entitas           ToEntitas `gorm:"foreignKey:IDEntitas"`
	CostCenter        *string   `gorm:"type:varchar(10)" json:"cost_center"`
	KdJabatan         string    `gorm:"type:varchar(20)" json:"kd_jabatan"`
	KdUnitOrg         string    `gorm:"type:varchar(20)" json:"kd_unit_org"`
	Nip               string    `gorm:"type:varchar(50)" json:"nip"`
	ApplicantName     string    `gorm:"type:varchar(100)" json:"applicant_name"`
	ApplicantUnit     string    `gorm:"type:varchar(200)" json:"applicant_unit"`
	ApplicantPosition string    `gorm:"type:varchar(200)" json:"applicant_position"`
	Name              string    `gorm:"type:varchar(200)" json:"name"`
	Description       string    `gorm:"type:text" json:"description"`
	Background        string    `gorm:"type:text" json:"background"`
	//UKP               string    `gorm:"type:text;not null"`
	Status  string `gorm:"type:varchar(50)" json:"status"`   // waiting_approval, approved, rejected, etc
	Stage   string `gorm:"type:varchar(50)" json:"stage"`    // draft, verifikasi, L1, L2, done
	KodeOpt string `gorm:"type:varchar(50)" json:"kode_opt"` // draft, verifikasi, L1, L2, done

	// ImpactAnalysisID *uint
	// ImpactAnalysis   *ImpactAnalysis `gorm:"foreignKey:ImpactAnalysisID"`

	// ImpactMeasurementID *uint
	// ImpactMeasurement   *ImpactMeasurement `gorm:"foreignKey:ImpactMeasurementID"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

type ToStatusInitiative struct {
	ID           uint         `gorm:"primaryKey"`
	Nip          string       `gorm:"type:varchar(50)" json:"nip"`
	Nama         string       `gorm:"type:varchar(150)" json:"nama"`
	Email        string       `gorm:"type:varchar(150)" json:"email"`
	Jabatan      string       `gorm:"type:varchar(255)" json:"jabatan"`
	Sebagai      string       `gorm:"type:varchar(50)" json:"sebagai"`
	LvlApproval  int8         `gorm:"type:int2" json:"lvl_approval"`
	OptApproval  string       `gorm:"type:varchar(10)" json:"opt_approval"`
	IDInitiative uint         `gorm:"type:int8" json:"id_initiative"`
	Initiative   ToInitiative `gorm:"foreignKey:IDInitiative"`
	Status       int8         `gorm:"type:int2" json:"status"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// type L1 struct {
// 	ID        uint   `gorm:"primaryKey"`
// 	Name      string `gorm:"not null"`
// 	CreatedAt time.Time
// }
