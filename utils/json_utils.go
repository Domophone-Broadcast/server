package utils

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

type Chimes map[string]string

type DoorbellConfig struct {
	Emitter      string `json:"emitter"`
	Chime        string `json:"chime"`
	Group        string `json:"group"`
	DefaultChime bool   `json:"default_chime"`
	LEDColor     int    `json:"led_color"`
}

type Device struct {
	Volume string   `json:"volume"`
	IpAdr  string   `json:"ip_adr"`
	Name   string   `json:"name"`
	Groups []string `json:"groups"`
}

type Devices struct {
	Devices []Device `json:"devices"`
}

func GenerateServerDefaults() {
	paths := GetServerPaths()

	if err := paths.CreateServerDirectories(); err != nil {
		fmt.Printf("Error creating directories: %v\n", err)
		return
	}
	fmt.Printf("Server directories created !")

	devices := []string{}
	writeJSONFile(paths.GetConfigPath("devices.json"), &devices)

	doorbell := DoorbellConfig{
		Emitter:      "",
		Chime:        "default.wav",
		Group:        "default",
		DefaultChime: true,
		LEDColor:     0x00000,
	}
	writeJSONFile(paths.GetConfigPath("doorbell.json"), doorbell)

	audioFiles := map[string]string{
		"default.wav": "chimes/default.wav",
	}
	writeJSONFile(paths.GetConfigPath("chimes.json"), audioFiles)
}

func (devices *Devices) AddNew(new Device) {
	devices.Devices = append(devices.Devices, new)

	writeJSONFile(Paths.GetConfigPath("devices.json"), &devices.Devices)
	log.Printf("Added new device %s to server with IP %s", new.Name, new.IpAdr)
}

func AddDeviceEntry(ipAddress string) {
	paths := GetServerPaths()
	devicesFile := paths.GetConfigPath("devices.json")

	var devices []string
	if data, err := os.ReadFile(devicesFile); err == nil {
		json.Unmarshal(data, &devices)
	}

	devices = append(devices, ipAddress)
	writeJSONFile(devicesFile, devices)

	fmt.Printf("Added device %s to server\n", ipAddress)
}

func ReadDevicesConfig() Devices {
	var devices []Device

	data, err := os.ReadFile(Paths.GetConfigPath("devices.json"))
	if err != nil {
		log.Printf("Error reading devices.json: %v\n", err)
		return Devices{}
	}
	err = json.Unmarshal(data, &devices)
	if err != nil {
		log.Printf("Error parsing devices.json: %v\n", err)
		return Devices{}
	}

	return Devices{Devices: devices}
}

func UpdateDoorbellJson(emitterIP string, chime string, groups string, defaultChime bool, ledColor int) {
	var config DoorbellConfig
	data, err := os.ReadFile(Paths.GetConfigPath("doorbell.json"))
	if err != nil {
		log.Printf("Error reading doorbell.json: %v\n", err)
		return
	}
	err = json.Unmarshal(data, &config)
	if err != nil {
		log.Printf("Error parsing doorbell.json: %v\n", err)
		return
	}

	config.Emitter = emitterIP
	config.Chime = chime
	config.Group = groups
	config.DefaultChime = defaultChime
	config.LEDColor = ledColor

	writeJSONFile(Paths.GetConfigPath("doorbell.json"), config)
}

func findDeviceByIP(ipAddress string, devices []Device) *Device {
	for _, device := range devices {
		if device.IpAdr == ipAddress {
			return &device
		}
	}
	fmt.Printf("Could not find device %s in server\n", ipAddress)
	return nil
}

func addChimeEntry(chimeName string) {
	paths := GetServerPaths()
	chimesFile := paths.GetConfigPath("chimes.json")

	chimes := make(map[string]string)
	if data, err := os.ReadFile(chimesFile); err == nil {
		json.Unmarshal(data, &chimes)
	}

	chimes[chimeName] = "chimes/" + chimeName
	writeJSONFile(chimesFile, chimes)
	logger.Success("Added chime %s to server\n", chimeName)
}

func remChimeEntry(chimeName string) {
	chimesFiles := Paths.GetConfigPath("chimes.json")
	chimes := make(map[string]string)
	if data, err := os.ReadFile(chimesFiles); err == nil {
		json.Unmarshal(data, &chimes)
	}
	delete(chimes, chimeName)
	writeJSONFile(chimesFiles, chimes)
	logger.Warn("Removed chimes %s from server\n config.", chimeName)
}

func writeJSONFile(path string, data interface{}) {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		fmt.Printf("Error marshalling json: %v\n", err)
		return
	}

	if err := os.WriteFile(path, jsonData, 0644); err != nil {
		fmt.Printf("Error writing json: %v\n", err)
		return
	}
}

func GetChimes(w http.ResponseWriter, r *http.Request) {
	data, err := os.ReadFile(filepath.Join(Paths.GetConfigPath("chimes.json")))
	if err != nil {
		http.Error(w, "Error reading chimes.json", http.StatusInternalServerError)
		logger.Error("Error reading chimes.json: %v\n", err)
		return
	}

	var chimes Chimes
	if err := json.Unmarshal(data, &chimes); err != nil {
		http.Error(w, "Error parsing chimes.json", http.StatusInternalServerError)
		logger.Error("Error parsing chimes.json: %v\n", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	w.Write(data)
}

func GetDoorbellConfig(w http.ResponseWriter, r *http.Request) {
	data, err := os.ReadFile(filepath.Join(Paths.GetConfigPath("doorbell.json")))
	if err != nil {
		http.Error(w, "Error reading doorbell.json", http.StatusInternalServerError)
	}

	var config DoorbellConfig
	if err := json.Unmarshal(data, &config); err != nil {
		http.Error(w, "Error parsing doorbell.json", http.StatusInternalServerError)
		logger.Error("Error parsing doorbell.json: %v\n", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Write(data)
}
