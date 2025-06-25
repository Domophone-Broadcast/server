package main

import "server/utils"

func (devices *Devices) playOnDevices(audioFile string) {
	for _, device := range devices.Devices {
		go utils.PingURL("http://" + device.IpAdr + utils.SelectAudio + audioFile)
	}
}
