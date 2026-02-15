package device

import (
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
	Volume       float64 `json:"volume"`
	ServerIP     string  `json:"server_ip"`
	ServerlessOn bool    `json:"serverless_on"`
	RadioDevice  bool    `json:"radio_device"`
	StartHour    int     `json:"start_hour"`
	StartMin     int     `json:"start_min"`
	StopHour     int     `json:"stop_hour"`
	StopMin      int     `json:"stop_min"`
	MulticastIp  string  `json:"multicast_ip"`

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

	device.Volume = 1.0
	device.Groups = []string{}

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

func getDeviceByID(db *gorm.DB, w http.ResponseWriter, r *http.Request, id int) {
	var device Device

	db.Where("id = ?", id).First(&device)

	deviceJson, _ := json.MarshalIndent(device, "", "  ")
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Write(deviceJson)
}

// GET get
func get(db *gorm.DB, w http.ResponseWriter, r *http.Request) {
	var devices []Device

	idStr := r.URL.Query().Get("id")
	if idStr != "" {
		id, _ := strconv.Atoi(idStr)
		getDeviceByID(db, w, r, id)
	} else {
		result := db.Find(&devices)
		if result.Error != nil {
			http.Error(w, "Error reading devices tab", http.StatusInternalServerError)
			logger.Errorf("Error reading devices tab: %v", result.Error)
		}

		devicesJson, err_marshal := json.MarshalIndent(devices, "", "  ")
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

		updates := make(map[string]interface{})
		updates["status"] = isNowWorking
		if isNowWorking {
			updates["last_seen"] = time.Now().Unix()
		}

		db.Model(&device).Updates(updates)
	}
}
