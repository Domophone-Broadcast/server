package device

import (
	"net/http"
	"server/features/doorbell"
	"server/utils"
	"sync"

	"gorm.io/gorm"
)

func Upload(devices []Device, file string) {
	var wg sync.WaitGroup
	for _, device := range devices {
		wg.Add(1)
		go func(ip string) {
			defer wg.Done()
			err := utils.UploadDevice(file, "http://"+ip+utils.UploadFile)
			if err != nil {
				logger.Errorf("Failed to upload on %s : %s", ip, err)
			}
		}(device.IpAdr)
	}
	wg.Wait()
}

func Play(devices []Device, audioFile string) {
	for _, device := range devices {
		logger.Info("Requested ", "http://"+device.IpAdr+utils.SelectAudio+audioFile)
		go func() {
			err := utils.TriggerGet("http://" + device.IpAdr + utils.SelectAudio + audioFile)
			if err != nil {
				logger.Errorf("Cannot reach %s : %s", device.IpAdr, err)
			}
		}()
	}
	return
}

func PlayWithDefaultAudio(devices []Device) {
	var dConfig = doorbell.LoadDoorbellConfig(utils.Database)
	for _, device := range devices {
		logger.Info("Requested ", "http://"+device.IpAdr+utils.SelectAudio+dConfig.Chime)
		go utils.TriggerGet("http://" + device.IpAdr + utils.SelectAudio + dConfig.Chime)
	}
	return
}

// PlayHandler handles requests to play audio on loudspeakers.
// SpecifyChime indicates whether the chime to be played will be specified in the request or if the default one will be used.
func PlayHandler(db *gorm.DB, specifyChime bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var devices []Device
		db.Find(&devices)
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		//		audioFile := r.URL.Query().Get("file")
		//		if audioFile == "" {
		//			http.Error(w, "missing 'file' query param", http.StatusBadRequest)
		//			return
		//		}
		go func() {
			if specifyChime {
				Play(devices, "pet.wav")
			} else {
				PlayWithDefaultAudio(devices)
			}
		}()

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Playing on all devices"))
	}
}
