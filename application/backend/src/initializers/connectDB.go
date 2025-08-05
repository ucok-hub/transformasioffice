package initializers

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

var DB2 *gorm.DB

func ConnectDB(config *Config) {
	var err error
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s search_path=%s  port=%s sslmode=disable TimeZone=Asia/Jakarta", config.DBHost, config.DBUserName, config.DBUserPassword, config.DBName, config.DBSchema, config.DBPort)
	dsn2 := fmt.Sprintf("host=%s user=%s password=%s dbname=%s search_path=%s  port=%s sslmode=disable TimeZone=Asia/Jakarta", "10.4.0.203", "dbadmin", "TB2wLCTYdCfAC3cLSW", "datawarehouse", "datamart", "5432")

	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to the Database")
	}
	fmt.Println("Connected Successfully to the Database")

	DB2, err = gorm.Open(postgres.Open(dsn2), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to the Database TO")
	}
	fmt.Println("Connected Successfully to the Database TO")
}
