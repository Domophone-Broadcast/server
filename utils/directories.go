package utils

import (
	"os"
	"path/filepath"
	"runtime"
)

// ServerPaths is the struct for the server directories.
// BaseDir is the main directory
// ConfigDir, ChimesDir, LogsDir and DataDir are the subfolders

var Paths = GetServerPaths()

type ServerPaths struct {
	BaseDir     string
	ConfigDir   string
	ChimesDir   string
	LogsDir     string
	DataDir     string
	DevicesData string
	Plugins     string
}

func GetServerPaths() ServerPaths {
	var baseDir string

	switch runtime.GOOS {
	case "windows":
		appData := os.Getenv("APPDATA")
		if appData == "" {
			appData = filepath.Join(os.Getenv("USERPROFILE"), "AppData", "Roaming")
		}
		baseDir = filepath.Join(appData, "DomophoneServer")
	case "darwin":
		homeDir, _ := os.UserHomeDir()
		baseDir = filepath.Join(homeDir, "Library", "Application Support", "DomophoneServer")
	case "linux":
		if os.Getuid() == 0 {
			baseDir = "/etc/domophoneserver"
		} else {
			homeDir, _ := os.UserHomeDir()
			configDir := os.Getenv("XDG_CONFIG_HOME")
			if configDir == "" {
				configDir = filepath.Join(homeDir, ".config")
			}
			baseDir = filepath.Join(configDir, "domophoneserver")
		}
	default:
		baseDir = "./domophoneserver_data"
	}

	return ServerPaths{
		BaseDir:     baseDir,
		ConfigDir:   filepath.Join(baseDir, "config"),
		ChimesDir:   filepath.Join(baseDir, "chimes"),
		LogsDir:     filepath.Join(baseDir, "logs"),
		DataDir:     filepath.Join(baseDir, "data"),
		DevicesData: filepath.Join(baseDir, "data", "devices"),
		Plugins:     filepath.Join(baseDir, "plugins"),
	}
}

func (sp ServerPaths) GetConfigPath(filename string) string {
	return filepath.Join(sp.ConfigDir, filename)
}

func (sp ServerPaths) GetChimePath(filename string) string {
	return filepath.Join(sp.ChimesDir, filename)
}

func (sp ServerPaths) GetLogsPath(filename string) string {
	return filepath.Join(sp.LogsDir, filename)
}

func (sp ServerPaths) GetDataPath(filename string) string {
	return filepath.Join(sp.DataDir, filename)
}

func (sp ServerPaths) GetBaseDir() string { return sp.BaseDir }

func (sp ServerPaths) GetChimeDirectory() string { return sp.ChimesDir }

func (sp ServerPaths) CreateServerDirectories() error {
	dirs := []string{
		sp.BaseDir,
		sp.ConfigDir,
		sp.ChimesDir,
		sp.LogsDir,
		sp.DataDir,
		sp.DevicesData,
		sp.Plugins,
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	return nil
}

func FileExists(filename string) bool {
	_, err := os.Stat(filename)
	return err == nil || !os.IsNotExist(err)
}
