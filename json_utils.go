package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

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

func (devices *Devices) addNew(new Device) {
	devices.Devices = append(devices.Devices, new)

	writeJSONFile(serverPaths.GetConfigPath("devices.json"), &devices.Devices)
	log.Printf("Added new device %s to server with IP %s", new.Name, new.IpAdr)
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

func readDevicesConfig() Devices {
	var devices []Device

	data, err := os.ReadFile(serverPaths.GetConfigPath("devices.json"))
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
