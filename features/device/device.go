package device

import (
	"encoding/json"
	"fmt"
	"server/features"

	"gorm.io/gorm"

	"io"
	"net/http"
	"os"
	"path/filepath"
	"server/utils"
)

type Device struct {
	Volume float64          `json:"volume"`
	IpAdr  string           `json:"ip_adr"`
	Name   string           `json:"name"`
	Groups []features.Group `gorm:"many2many:device_groups" json:"groups"`
	ID     uint             `gorm:"primaryKey" json:"id"`
}

var devices []Device

func init() {
	utils.Database.Find(&devices)
}

func (device *Device) isExist(db *gorm.DB) bool {
	var count int64
	db.Model(&Device{}).Where("ip_adr = ? OR name = ?", device.IpAdr, device.Name).Count(&count)
	return count < 0
}

func AddNew(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Error reading body", http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		var device Device

		device.Volume = 1.0
		device.Groups = []features.Group{}

		err = json.Unmarshal(body, &device)
		if err != nil {
			http.Error(w, "Error parsing body", http.StatusBadRequest)
			return
		}

		if device.isExist(db) {
			http.Error(w, "Device already exists", http.StatusBadRequest)
			return
		}

		db.Create(&device)

		logger.Successf("Added new device %s to server with IP %s", device.Name, device.IpAdr)

		w.WriteHeader(http.StatusOK)
	}
}

func FindDeviceByIP(ipAddress string, devices []Device) *Device {
	for _, device := range devices {
		if device.IpAdr == ipAddress {
			return &device
		}
	}
	fmt.Printf("Could not find device %s in server\n", ipAddress)
	return nil
}

// GET GetDevices
func GetDevices(w http.ResponseWriter, r *http.Request) {
	data, err := os.ReadFile(filepath.Join(utils.Paths.GetConfigPath(features.DevicesFile)))
	if err != nil {
		http.Error(w, "Error reading devices.json", http.StatusInternalServerError)
	}

	var devices []Device
	if err := json.Unmarshal(data, &devices); err != nil {
		http.Error(w, "Error parsing doorbell.json", http.StatusInternalServerError)
		logger.Errorf("Error parsing doorbell.json: %v\n", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Write(data)
}
