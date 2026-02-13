package device

import (
	"net/http"
	"server/network"
	"server/shared"
	"server/utils"
	"sync"

	"gorm.io/gorm"
)

func Upload(db *gorm.DB, file string) error {
	var devices []Device
	db.Find(&devices)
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
	return nil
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
	for _, device := range devices {
		logger.Info("Requested ", "http://"+device.IpAdr+utils.SelectAudio)
		go utils.TriggerGet("http://" + device.IpAdr + utils.SelectAudio)
	}
	return
}

func DeleteFileOnEach(devices []Device, filename string) {
	for _, device := range devices {
		logger.Info("Requested" + "http://" + device.IpAdr + utils.DeleteFile + filename)
		go utils.TriggerGet("http://" + device.IpAdr + utils.DeleteFile + filename)
	}
}

func SendPlay() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

	}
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
		if specifyChime {
			logger.Info("Sending play")
			message := "PLAY " + r.URL.Query().Get("file")
			_, err := network.UdpConn.WriteToUDP([]byte(message), network.BroadcastAdrr)
			if err != nil {
				panic(err)
			}
		} else {
			var config shared.Doorbell
			db.Find(&config)
			logger.Info("Sending play")
			message := "PLAY " + config.Chime
			_, err := network.UdpConn.WriteToUDP([]byte(message), network.BroadcastAdrr)
			if err != nil {
				panic(err)
			}
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Playing on all devices"))
	}
}
