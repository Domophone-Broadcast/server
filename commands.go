package main

import (
	"fmt"
	"server/utils"
	"sync"
)

func (devices *Devices) playOnDevices(audioFile string) {
	for _, device := range devices.Devices {
		go utils.PingURL("http://" + device.IpAdr + utils.SelectAudio + audioFile)
	}
}

func (devices *Devices) uploadOnDevices(file string) {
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
