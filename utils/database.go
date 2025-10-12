package utils

import (
	"path/filepath"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var Database *gorm.DB
var Err error

func init() {
	path := GetServerPaths().BaseDir
	Database, Err = gorm.Open(sqlite.Open(filepath.Join(path, "domophone.db")), &gorm.Config{})
	if Err != nil {
		logger.Error("Failed to connect database")
		panic("failed to connect database")
	}
	logger.Success("Connected to database")
}
