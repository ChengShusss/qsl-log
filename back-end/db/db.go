package db

import (
	"github.com/chengshusss/sql-log/back-end/model"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// db global variable to use the database connection
var db *gorm.DB

func GetDB() *gorm.DB {
	if db == nil {
		InitDB()
	}

	return db
}

// initDB initializes the database connection
func InitDB() {
	var err error
	db, err = gorm.Open(sqlite.Open("./data/qsl.db"), &gorm.Config{})
	if err != nil {
		panic("failed to connect to database: " + err.Error())
	}

	// AutoMigrate the schema to ensure user table exists
	if err := db.AutoMigrate(&model.User{}); err != nil {
		panic("failed to migrate database: " + err.Error())
	}
}
