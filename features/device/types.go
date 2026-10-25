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
	Ssid            string  `json:"ssid"`
	ServerIp        string  `json:"server_ip"`
	DefaultChime    string  `json:"default_chime"`
	FirmwareVersion string  `json:"firmware_version"`
	ServerlessOn    bool    `json:"serverless_on"`
	RadioDevice     bool    `json:"radio_device"`
	StartTime       []int   `json:"start_time" gorm:"serializer:json"`
	StopTime        []int   `json:"stop_time"  gorm:"serializer:json"`
	Volume          float64 `json:"volume"`
	SpeakerEnabled  bool    `json:"speaker_enabled"`
	MulticastIp     string  `json:"multicast_ip"`
}
