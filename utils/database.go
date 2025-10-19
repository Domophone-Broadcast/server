package utils

import (
	"path/filepath"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var Database *gorm.DB
var Err error

func InitDB() {
	path := GetServerPaths().BaseDir
	Database, Err = gorm.Open(sqlite.Open(filepath.Join(path, "server.domo")), &gorm.Config{})
	if Err != nil {
		logger.Error("Failed to connect database")
		panic("failed to connect database")
	}
	logger.Success("Connected to database")
}
