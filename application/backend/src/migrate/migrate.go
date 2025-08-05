package main

import (
	"fmt"
	"log"

	"appGO/initializers"
	"appGO/models"
)

func init() {
	config, err := initializers.LoadConfig(".")
	if err != nil {
		log.Fatal("🚀 Could not load environment variables", err)
	}

	initializers.ConnectDB(&config)
}

func main() {
	initializers.DB.Exec("CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\"")

	initializers.DB.AutoMigrate(&models.LogAction{})
	initializers.DB.Exec("CREATE EXTENSION IF NOT EXISTS pgcrypto")
	initializers.DB.AutoMigrate(&models.AppSecret{})
	initializers.DB.Exec(`ALTER TABLE app_secrets ALTER COLUMN secret_key SET DEFAULT encode(gen_random_bytes(16), 'hex')`)
	initializers.DB.AutoMigrate(&models.NavMenu{})
	initializers.DB.AutoMigrate(&models.MenuItem{})
	initializers.DB.AutoMigrate(&models.RoleAkses{})
	initializers.DB.AutoMigrate(&models.RoleMenu{})
	initializers.DB.AutoMigrate(&models.OptMaster{})
	initializers.DB.AutoMigrate(&models.Version{})
	initializers.DB.AutoMigrate(&models.ToEntitas{})
	initializers.DB.AutoMigrate(&models.ToStage{})
	initializers.DB.AutoMigrate(&models.ToApprovalRole{})
	initializers.DB.AutoMigrate(&models.ToApprovalMatrix{})
	initializers.DB.AutoMigrate(&models.ToImpactAnalysis{})
	initializers.DB.AutoMigrate(&models.ToImpactMeasurement{})
	initializers.DB.AutoMigrate(&models.ToInitiative{})
	initializers.DB.AutoMigrate(&models.ToStatusInitiative{})

	fmt.Println("Migration complete")
}
