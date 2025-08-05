package models

import (
	"time"
)

type User struct {
	ID        int64     `gorm:"primary_key;autoIncrement" json:"id"`
	Name      string    `gorm:"type:varchar(255);not null" json:"name"`
	Email     string    `gorm:"uniqueIndex;not null" json:"email"`
	Password  string    `gorm:"not null" json:"-"`
	Role      string    `gorm:"type:varchar(255);not null" json:"role"`
	IsAktif   bool      `gorm:"type:bool;default:true" json:"is_aktif"`
	CreatedAt time.Time `gorm:"type:timestamp;not null;default:now()" json:"-"`
	UpdatedAt time.Time `gorm:"type:timestamp;not null;default:now()" json:"-"`
}

type SignUpInput struct {
	Name            string `json:"name" binding:"required"`
	Email           string `json:"email" binding:"required"`
	Password        string `json:"password" binding:"required,min=8"`
	PasswordConfirm string `json:"passwordConfirm" binding:"required"`
}

type SignInInput struct {
	Email    string `json:"email"  binding:"required"`
	Password string `json:"password"  binding:"required"`
}

type UserResponse struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UserJwtPayload struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

type UserPasetoPayload struct {
	Nip string `json:"nip"`
}

type Response struct {
	Code               int        `json:"code"`
	TotalSeluruhData   int        `json:"total_seluruh_data"`
	TotalTampilkanData int        `json:"total_tampilkan_data"`
	Status             int        `json:"status"`
	Data               []Employee `json:"data"`
}

type Employee struct {
	Nip                        string `json:"nip"`
	Nik                        string `json:"nik"`
	NmPeg                      string `json:"nm_peg"`
	StatusPeg                  string `json:"status"`
	Active                     string `json:"active"`
	JnsKelaminPeg              string `json:"jns_kelamin_peg"`
	Alamat                     string `json:"alamat"`
	Kodepos                    string `json:"kodepos"`
	Telepon                    string `json:"telepon"`
	KdJabatan                  string `json:"kd_jabatan"`
	NmJabatan                  string `json:"nm_jabatan"`
	KdUnitOrg                  string `json:"kd_unit_org"`
	NmUnitOrg                  string `json:"nm_unit_org"`
	Posisi                     string `json:"posisi"`
	KdPosisi                   string `json:"kd_posisi"`
	NmDirektorat               string `json:"nm_direktorat"`
	NmDivisi                   string `json:"nm_divisi"`
	NmDepartemen               string `json:"nm_departemen"`
	NmUnit                     string `json:"nm_unit"`
	KdFungsiBidang             string `json:"kd_fungsi_bidang"`
	NmFungsiBidang             string `json:"nm_fungsi_bidang"`
	KdFungsiBidangLvl1         string `json:"kd_fungsi_bidang_lvl1"`
	NmFungsiBidangLvl1         string `json:"nm_fungsi_bidang_lvl1"`
	KdFungsiBidangLvl2         string `json:"kd_fungsi_bidang_lvl2"`
	NmFungsiBidangLvl2         string `json:"nm_fungsi_bidang_lvl2"`
	KdFungsiBidangLvl3         string `json:"kd_fungsi_bidang_lvl3"`
	NmFungsiBidangLvl3         string `json:"nm_fungsi_bidang_lvl3"`
	KdKantor                   string `json:"kd_kantor"`
	NmKantor                   string `json:"nm_kantor"`
	Email                      string `json:"email"`
	Email2                     string `json:"email_2"`
	TglLahir                   string `json:"tgl_lahir"`
	TempatLahirPeg             string `json:"tempat_lahir_peg"`
	CmpID                      string `json:"cmp_id"`
	Perusahaan                 string `json:"perusahaan"`
	KdStatusKepeg              string `json:"kd_status_kepeg"`
	Handphone1                 string `json:"handphone_1"`
	IsProyek                   string `json:"is_proyek"`
	NoSK                       string `json:"no_sk"`
	TglSK                      string `json:"tgl_sk"`
	KdDep                      string `json:"kd_dep"`
	Ntname                     string `json:"ntname"`
	NoSpk                      string `json:"no_spk"`
	NamaReal                   string `json:"nama_real"`
	NamaProyek                 string `json:"nama_proyek"`
	CostCenter                 string `json:"cost_center"`
	CostCenterDeskripsi        string `json:"cost_center_deskripsi"`
	CostCenterParent           string `json:"cost_center_parent"`
	CostCenterParentDeskripsi  string `json:"cost_center_parent_deskripsi"`
	NmAgama                    string `json:"nm_agama"`
	Lokasi                     string `json:"lokasi"`
	JnsOrganisasi              string `json:"jns_organisasi"`
	JnsKantor                  string `json:"jns_kantor"`
	IsHolding                  string `json:"is_holding"`
	FotoURL                    string `json:"foto_url"`
	KdPropinsiKTP              string `json:"kd_propinsi_ktp"`
	NamaPropinsiKTP            string `json:"nama_propinsi_ktp"`
	KdKabupatenKTP             string `json:"kd_kabupaten_ktp"`
	NamaKabupatenKTP           string `json:"nama_kabupaten_ktp"`
	Usia                       string `json:"usia"`
	KdJabatanRangkap           string `json:"kd_jabatan_rangkap"`
	KdKantorRangkap            string `json:"kd_kantor_rangkap"`
	KdPangkatRangkap           string `json:"kd_pangkat_rangkap"`
	NoSpkRangkap               string `json:"no_spk_rangkap"`
	KdFungsiBidangRangkap      string `json:"kd_fungsi_bidang_rangkap"`
	KdPosisiRangkap            string `json:"kd_posisi_rangkap"`
	CostCenterRangkap          string `json:"cost_center_rangkap"`
	CostCenterDeskripsiRangkap string `json:"cost_center_deskripsi_rangkap"`
	PosisiRangkap              string `json:"posisi_rangkap"`
	NipAtasan                  string `json:"nip_atasan"`
	HandphoneAtasan            string `json:"handphone_atasan"`
	EmailAtasan                string `json:"email_atasan"`
	FuaName                    string `json:"fua_name"`
	WiaAccessName              string `json:"wia_accessname"`
	TmtPegawai                 string `json:"tmt_pegawai"`
	ThnMasaKerjaCur            string `json:"thn_masa_kerja_cur"`
	BlnMasaKerjaCur            string `json:"bln_masa_kerja_cur"`
}
