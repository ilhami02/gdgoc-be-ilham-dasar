package config

import (
	// "database/sql"
	"fmt"
	"os"

	"belajar-gin/models"

	"gorm.io/gorm"
	"gorm.io/driver/mysql"

	// _ "github.com/go-sql-driver/mysql"
)

var DB *gorm.DB

func ConnectDB() {
	dbUser := os.Getenv("DB_USER")
	dbPass := os.Getenv("DB_PASSWORD")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_NAME")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", dbUser, dbPass, dbHost, dbPort, dbName)

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	
	if err != nil {
		panic("Gagal konek database: " + err.Error())
	}

	DB.AutoMigrate(&models.User{})

	fmt.Println("Koneksi GORM & Migrasi Berhasil!")
}