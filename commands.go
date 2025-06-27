package main

import (
	"fmt"
	"server/utils"
	"sync"
)

func playOnDevices(devices *utils.Devices, audioFile string) {
	for _, device := range devices.Devices {
		go utils.PingURL("http://" + device.IpAdr + utils.SelectAudio + audioFile)
	}
}

func uploadOnDevices(devices *utils.Devices, file string) {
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
