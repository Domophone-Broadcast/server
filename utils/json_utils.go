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
	LEDColor     string `json:"led_color"`
}

func GenerateServerDefaults() {
	paths := GetServerPaths()

	if err := paths.CreateServerDirectories(); err != nil {
		fmt.Printf("Error creating directories: %v\n", err)
		return
	}
	fmt.Printf("Server directories created !")

	devices := []string{}
	WriteJSONFile(paths.GetConfigPath("devices.json"), &devices)

	groups := []string{}
	WriteJSONFile(paths.GetConfigPath("groups.json"), &groups)

	doorbell := DoorbellConfig{
		Emitter:      "",
		Chime:        "default.wav",
		Group:        "default",
		DefaultChime: true,
		LEDColor:     "#FFFFF",
	}
	WriteJSONFile(paths.GetConfigPath("doorbell.json"), doorbell)

	audioFiles := map[string]string{
		"default.wav": "chimes/default.wav",
	}
	WriteJSONFile(paths.GetConfigPath("chimes.json"), audioFiles)
	WriteJSONFile(paths.GetDataPath("alarms.json"), []string{})
}

func AddDeviceEntry(ipAddress string) {
	paths := GetServerPaths()
	devicesFile := paths.GetConfigPath("devices.json")

	var devices []string
	if data, err := os.ReadFile(devicesFile); err == nil {
		json.Unmarshal(data, &devices)
	}

	devices = append(devices, ipAddress)
	WriteJSONFile(devicesFile, devices)

	fmt.Printf("Added device %s to server\n", ipAddress)
}

func UpdateDoorbellJson(emitterIP string, chime string, groups string, defaultChime bool, ledColor string) {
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

	WriteJSONFile(Paths.GetConfigPath("doorbell.json"), config)
}

func addChimeEntry(chimeName string) {
	paths := GetServerPaths()
	chimesFile := paths.GetConfigPath("chimes.json")

	chimes := make(map[string]string)
	if data, err := os.ReadFile(chimesFile); err == nil {
		json.Unmarshal(data, &chimes)
	}

	chimes[chimeName] = "chimes/" + chimeName
	WriteJSONFile(chimesFile, chimes)
	logger.Success("Added chime %s to server\n", chimeName)
}

func remChimeEntry(chimeName string) {
	chimesFiles := Paths.GetConfigPath("chimes.json")
	chimes := make(map[string]string)
	if data, err := os.ReadFile(chimesFiles); err == nil {
		json.Unmarshal(data, &chimes)
	}
	delete(chimes, chimeName)
	WriteJSONFile(chimesFiles, chimes)
	logger.Warn("Removed chimes %s from server\n config.", chimeName)
}

func WriteJSONFile(path string, data interface{}) {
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
