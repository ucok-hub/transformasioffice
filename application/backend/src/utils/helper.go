package utils

import (
	"fmt"

	"gorm.io/gorm"
)

// PeriodeToYearMonth mengubah periode yyyymm menjadi (tahun, bulan)
func PeriodeToYearMonth(periode int) (int, int, error) {
	if periode < 100000 || periode > 999999 {
		return 0, 0, fmt.Errorf("format periode tidak valid: %d", periode)
	}

	year := periode / 100
	month := periode % 100

	if month < 1 || month > 12 {
		return 0, 0, fmt.Errorf("bulan tidak valid: %d", month)
	}

	return year, month, nil
}

type ResultDivisi struct {
	KeyProfitCenter string
	KodeDivisi      string
	NamaDivisi      string
}

func MapDivisiByProfitCenter(dbDivisi *gorm.DB, tahun int, profitCenters []string) map[string]ResultDivisi {
	var formattedKeys []string
	for _, pc := range profitCenters {
		formattedKeys = append(formattedKeys, fmt.Sprintf("%d-%s", tahun, pc))
	}

	// Query
	var divisiResults []ResultDivisi
	dbDivisi.Raw(`
		SELECT key_profit_center, parent AS kode_divisi, description AS nama_divisi
		FROM bw_power_bi_roles
		WHERE key_profit_center IN ?
	`, formattedKeys).Scan(&divisiResults)

	// Build map
	result := make(map[string]ResultDivisi)
	for _, d := range divisiResults {
		result[d.KeyProfitCenter] = d
	}
	return result
}
