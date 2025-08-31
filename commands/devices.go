package commands

import (
	"fmt"
	"net/http"
	"server/models"
	"server/utils"
	"sync"
)

var logger = utils.NewLogger("COMMANDS")

func uploadOnDevices(devices *models.Devices, file string) {
	var wg sync.WaitGroup
	for _, device := range devices.Devices {
		wg.Add(1)
		go func(ip string) {
			defer wg.Done()
			err := utils.UploadD1(file, "http://"+ip+utils.UploadFile)
			if err != nil {
				fmt.Println("Failed to upload on ", ip, " : ", err)
			}
		}(device.IpAdr)
	}
	wg.Wait()
}

func PlayOnDevices(devices *models.Devices, audioFile string) {
	for _, device := range devices.Devices {
		logger.Success("Requested ", "http://"+device.IpAdr+utils.SelectAudio+audioFile)
		go utils.PingURL("http://" + device.IpAdr + utils.SelectAudio + audioFile)
	}
	return
}

func PlayOnDevicesWithDefaultAudio(devices *models.Devices) {
	var dConfig = models.LoadDoorbellConfig()
	for _, device := range devices.Devices {
		logger.Success("Requested ", "http://"+device.IpAdr+utils.SelectAudio+dConfig.Chime)
		go utils.PingURL("http://" + device.IpAdr + utils.SelectAudio + dConfig.Chime)
	}
	return
}

// PlayHandler handles requests to play audio on loudspeakers.
// SpecifyChime indicates whether the chime to be played will be specified in the request or if the default one will be used.
func PlayHandler(devices *models.Devices, specifyChime bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		audioFile := r.URL.Query().Get("file")
		if audioFile == "" {
			http.Error(w, "missing 'file' query param", http.StatusBadRequest)
			return
		}

		if specifyChime {
			PlayOnDevices(devices, audioFile)
		} else {
			PlayOnDevicesWithDefaultAudio(devices)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Playing on all devices"))
	}
}
