package main

import (
	"fmt"
	"log"

	"appGO/initializers"
	"appGO/models"

	"appGO/utils"
)

func init() {
	config, err := initializers.LoadConfig(".")
	if err != nil {
		log.Fatal("🚀 Could not load environment variables", err)
	}
	initializers.ConnectDB(&config)
}

func main() {
	hashpassword, err := utils.HashPassword("admin123")
	if err != nil {
		log.Fatal(err)
	}

	user := &models.User{
		Name:     "Admin",
		Email:    "admin@example.com",
		Password: hashpassword,
		Role:     "admin",
	}

	var nav_menus = []models.NavMenu{
		{
			Menu:      "Dashboard",
			Jenis:     "NavGroup",
			SubMenu:   "",
			Judul:     "Dashboard",
			Icon:      "bx-home-smile",
			LinkPath:  "",
			OrderId:   1,
			CreatedBy: "Admin",
		},
		{
			Menu:      "Analytics",
			Jenis:     "NavLink",
			SubMenu:   "",
			Judul:     "Dashboard",
			Icon:      "",
			LinkPath:  "/dashboard",
			OrderId:   2,
			CreatedBy: "Admin",
		},
		{
			Menu:      "Dashbosrds",
			Jenis:     "NavGroupClose",
			SubMenu:   "",
			Judul:     "",
			Icon:      "bx-home-smile",
			LinkPath:  "",
			OrderId:   3,
			CreatedBy: "Admin",
		},
		{
			Menu:      "Dokumen",
			Jenis:     "NavSectionTitle",
			SubMenu:   "",
			Judul:     "",
			Icon:      "",
			LinkPath:  "",
			OrderId:   4,
			CreatedBy: "Admin",
		},
		{
			Menu:      "Dokumen",
			Jenis:     "NavGroup",
			SubMenu:   "",
			Judul:     "",
			Icon:      "bx bx-box",
			LinkPath:  "",
			OrderId:   5,
			CreatedBy: "Admin",
		},
		{
			Menu:      "Kontrak Klaim",
			Jenis:     "NavLink",
			SubMenu:   "",
			Judul:     "Kontrak",
			Icon:      "",
			LinkPath:  "/kontrak",
			OrderId:   6,
			CreatedBy: "Admin",
		},
		{
			Menu:      "Surat Dokumen Hukum",
			Jenis:     "NavLink",
			SubMenu:   "",
			Judul:     "Surat",
			Icon:      "",
			LinkPath:  "/surat",
			OrderId:   7,
			CreatedBy: "Admin",
		},
		{
			Menu:      "Dokumen",
			Jenis:     "NavGroupClose",
			SubMenu:   "",
			Judul:     "",
			Icon:      "bx bx-box",
			LinkPath:  "",
			OrderId:   8,
			CreatedBy: "Admin",
		},
		{
			Menu:      "Master Data",
			Jenis:     "NavSectionTitle",
			SubMenu:   "",
			Judul:     "",
			Icon:      "",
			LinkPath:  "",
			OrderId:   9,
			CreatedBy: "Admin",
		},
		{
			Menu:      "Company",
			Jenis:     "NavLink",
			SubMenu:   "",
			Judul:     "Perusahaan",
			Icon:      "bx bxs-buildings",
			LinkPath:  "/company",
			OrderId:   10,
			CreatedBy: "Admin",
		},
		{
			Menu:      "Divisi",
			Jenis:     "NavLink",
			SubMenu:   "",
			Judul:     "Divisi",
			Icon:      "bx bx-briefcase-alt-2",
			LinkPath:  "/divisi",
			OrderId:   11,
			CreatedBy: "Admin",
		},
		{
			Menu:      "Proyek",
			Jenis:     "NavLink",
			SubMenu:   "",
			Judul:     "Proyek",
			Icon:      "bx bx-hard-hat",
			LinkPath:  "/proyek",
			OrderId:   12,
			CreatedBy: "Admin",
		},
	}

	var role_akses = []models.RoleAkses{
		{
			KdJabatan: "Admin",
			KdUnitOrg: "Admin",
			RoleAkses: "Admin",
		},
	}

	if err := initializers.DB.Create(&user).Error; err != nil {
		log.Fatal(err)
	}

	for i := 0; i < len(nav_menus); i++ {
		initializers.DB.Create(&nav_menus[i])
	}

	for i := 0; i < len(role_akses); i++ {
		initializers.DB.Create(&role_akses[i])
	}

	for i := int64(0); i < 12; i++ {
		initializers.DB.Create(&models.RoleMenu{
			Kode:       "Admin",
			IdMenu:     i + 1,
			Keterangan: "",
		})
	}

	fmt.Println("🚀 Database seeded successfully")

}
