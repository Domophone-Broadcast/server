package models

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"server/utils"
)

type Device struct {
	Volume string `json:"volume"`
	IpAdr  string `json:"ip_adr"`
	Name   string `json:"name"`
	/* Type can be 'ls' for a loudspeaker device and 'ts' for a transmitter device */
	Type   string   `json:"type"`
	Groups []string `json:"groups"`
}

type Devices struct {
	Devices []Device `json:"devices"`
}

func (devices *Devices) AddNew(new Device) {
	devices.Devices = append(devices.Devices, new)

	utils.WriteJSONFile(utils.Paths.GetConfigPath("devices.json"), &devices.Devices)
	log.Printf("Added new device %s to server with IP %s", new.Name, new.IpAdr)
}

func ReadDevicesConfig() Devices {
	var devices []Device

	data, err := os.ReadFile(utils.Paths.GetConfigPath("devices.json"))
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

func GetDevices(w http.ResponseWriter, r *http.Request) {
	data, err := os.ReadFile(filepath.Join(utils.Paths.GetConfigPath("devices.json")))
	if err != nil {
		http.Error(w, "Error reading devices.json", http.StatusInternalServerError)
	}

	var devices []Device
	if err := json.Unmarshal(data, &devices); err != nil {
		http.Error(w, "Error parsing doorbell.json", http.StatusInternalServerError)
		log.Println("Error parsing doorbell.json: %v\n", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Write(data)
}
