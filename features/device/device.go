package device

import (
	"bytes"
	"encoding/json"
	"fmt"
	"server/events"
	"strconv"
	"time"

	"gorm.io/gorm"

	"io"
	"net/http"
)

type Device struct {
	//Device settings
	Config DeviceConfig `gorm:"serializer:json" json:"config"`

	//Server info
	IpAdr string `json:"ip_adr"`
	Name  string `json:"name"`
	//TODO Groups or string tab of group names ?
	Groups    []string `gorm:"serializer:json" json:"groups"`
	Status    bool     `json:"status"`
	FirstSeen int64    `json:"first_seen"`
	LastSeen  int64    `json:"last_seen"`
	ID        uint     `gorm:"primaryKey" json:"id"`
}

var devices []Device

func Handler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PATCH, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		switch r.Method {
		case http.MethodGet:
			get(db, w, r)
		case http.MethodPost:
			add(db, w, r)
		case http.MethodPatch:
			patch(db, w, r)
		case http.MethodDelete:
		}
	}
}

func (device *Device) isExist(db *gorm.DB) bool {
	var count int64
	db.Model(&Device{}).Where("ip_adr = ? OR name = ?", device.IpAdr, device.Name).Count(&count)
	return count < 0
}

func add(db *gorm.DB, w http.ResponseWriter, r *http.Request) {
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

	device.Groups = []string{}

	err = json.Unmarshal(body, &device)
	if err != nil {
		http.Error(w, "Error parsing body", http.StatusBadRequest)
		return
	}

	resp, err := http.Get(fmt.Sprintf("http://%s/config", device.IpAdr))
	confBdy, err := io.ReadAll(resp.Body)
	var config DeviceConfig
	err = json.Unmarshal(confBdy, &config)

	device.Config = config

	if device.isExist(db) {
		http.Error(w, "Device already exists", http.StatusBadRequest)
		return
	}

	db.Create(&device)

	logger.Infof("Added new device %s to server with IP %s", device.Name, device.IpAdr)

	w.WriteHeader(http.StatusOK)
}

//For the next functions, "GET" will return an http response and "FIND" will return an object.

func FindDeviceByIP(ipAddress string, devices []Device) *Device {
	for _, device := range devices {
		if device.IpAdr == ipAddress {
			return &device
		}
	}
	fmt.Printf("Could not find device %s in server\n", ipAddress)
	return nil
}

func getDeviceByID(db *gorm.DB, w http.ResponseWriter, r *http.Request, id int) Device {
	var device Device
	client := &http.Client{Timeout: 3 * time.Second}

	if err := db.Where("id = ?", id).First(&device).Error; err != nil {
		logger.Error("Device not found", "err", err.Error())
	}

	resp, err := client.Get(fmt.Sprintf("http://%s/config", device.IpAdr))
	if err != nil {
		logger.Error("Failed to read device", "err", err.Error())
		device.Config = DeviceConfig{}
		device.Status = false
	} else {
		defer resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			confBdy, errBdy := io.ReadAll(resp.Body)
			if errBdy != nil {
				logger.Error("Error while reading body", "err", errBdy.Error())
			}
			var config DeviceConfig
			errMarshal := json.Unmarshal(confBdy, &config)
			if errMarshal != nil {
				logger.Error("Error while parsing device config", "err", errMarshal.Error())
			}
			device.Config = config
		} else {
			device.Config = DeviceConfig{}
			device.Status = false
		}
	}

	return device

}

func getDeviceByIDHttp(db *gorm.DB, w http.ResponseWriter, r *http.Request, id int) {
	device := getDeviceByID(db, w, r, id)
	deviceJson, err := json.MarshalIndent(device, "", "  ")
	if err != nil {
		logger.Error("Error while parsing device", "err", err.Error())
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Write(deviceJson)
}

// func getDeviceConfigFromID(db *gorm.DB, id int) DeviceConfig {
// 	var device Device
// 	db.Where("id = ?", id).First(&device)

// 	resp, err := http.Get(fmt.Sprintf("http://%s/config", device.IpAdr))
// 	if err != nil {
// 		logger.Error("Failed to read device...")
// 	}
// 	confBdy, err := io.ReadAll(resp.Body)
// 	var config DeviceConfig
// 	err = json.Unmarshal(confBdy, &config)

// 	return config
// }

// GET get
func get(db *gorm.DB, w http.ResponseWriter, r *http.Request) {
	var devices []Device
	var computedDevices []Device

	idStr := r.URL.Query().Get("id")
	if idStr != "" {
		id, _ := strconv.Atoi(idStr)
		getDeviceByIDHttp(db, w, r, id)
	} else {
		result := db.Find(&devices)
		for _, device := range devices {
			computedDevices = append(computedDevices, getDeviceByID(db, w, r, int(device.ID)))
		}
		if result.Error != nil {
			http.Error(w, "Error reading devices tab", http.StatusInternalServerError)
			logger.Errorf("Error reading devices tab: %v", result.Error)
		}

		devicesJson, err_marshal := json.MarshalIndent(computedDevices, "", "  ")
		if err_marshal != nil {
			fmt.Printf("Error marshalling json: %v\n", "")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Write(devicesJson)
	}
}

func patch(db *gorm.DB, w http.ResponseWriter, r *http.Request) {
	//idStr := r.URL.Query().Get("id")
	//id, _ := strconv.Atoi(idStr)

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error reading body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var device Device

	err = json.Unmarshal(body, &device)
	if err != nil {
		http.Error(w, "Error parsing body", http.StatusBadRequest)
		return
	}

	if device.isExist(db) {
		http.Error(w, "Device already exists", http.StatusBadRequest)
		return
	}

	confJson, err_marshal := json.MarshalIndent(device.Config, "", "  ")
	if err_marshal != nil {
		logger.Errorf("Error parsing : %s", err_marshal)
	}

	resp, err := http.Post("http://"+device.IpAdr+"/config", "application/json", bytes.NewBuffer(confJson))
	if err != nil {
		logger.Errorf("Error when updating device config: %s", err)
	} else {
		logger.Infof("Successfully updated device %s", device.ID)
	}

	defer resp.Body.Close()

	db.Model(&device).Updates(device)

	logger.Infof("Patched device %s on server with id %s.", device.Name, device.ID)

	events.Global.Emit("onDeviceUpdate", device)

	w.WriteHeader(http.StatusOK)
}

func checkStatus(db *gorm.DB) {
	var devices []Device
	err := db.Find(&devices)
	if err != nil {
		logger.Errorf("Error finding devices in db %v", err)
		return
	}

	client := http.Client{Timeout: time.Second * 2}

	for _, device := range devices {
		resp, err := client.Head("http://" + device.IpAdr)
		isNowWorking := (err != nil || resp.StatusCode == http.StatusNotModified || resp.StatusCode == http.StatusOK)

		updates := make(map[string]any)
		updates["status"] = isNowWorking
		if isNowWorking {
			updates["last_seen"] = time.Now().Unix()
		}

		db.Model(&device).Updates(updates)
	}
}
