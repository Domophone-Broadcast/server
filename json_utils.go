package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type DoorbellConfig struct {
	Emitter      string `json:"emitter"`
	Chime        string `json:"chime"`
	Group        string `json:"group"`
	DefaultChime bool   `json:"default_chime"`
	LEDColor     int    `json:"led_color"`
}

func generateServerDefaults() {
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

func addDeviceEntry(ipAddress string) {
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

func addChimeEntry(chimeName string) {
	paths := GetServerPaths()
	chimesFile := paths.GetConfigPath("chimes.json")

	chimes := make(map[string]string)
	if data, err := os.ReadFile(chimesFile); err == nil {
		json.Unmarshal(data, &chimes)
	}

	chimes[chimeName] = "chimes/" + chimeName
	writeJSONFile(chimesFile, chimes)
	fmt.Printf("Added chime %s to server\n", chimeName)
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
