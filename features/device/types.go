package device

import (
	"os"
	"time"

	"github.com/charmbracelet/log"
)

var logger = log.NewWithOptions(os.Stderr, log.Options{
	ReportTimestamp: true,
	TimeFormat:      time.DateTime,
	Prefix:          "device",
})

type DeviceConfig struct {
	Ssid         string `json:"ssid"`
	ServerIp     string `json:"server_ip"`
	DefaultChime string `json:"default_chime"`
	ServerlessOn string `json:"serverless_on"`
	RadioDevice  string `json:"radio_device"`
	StartTime    [2]int `json:"start_time"`
	StopTime     [2]int `json:"stop_time"`
	Volume       string `json:"volume"`
	MulticastIp  string `json:"multicast_ip"`
}
