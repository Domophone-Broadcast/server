package shared

type Doorbell struct {
	ID int `gorm:"primaryKey" json:"id"`
	//Path of the chime wav file
	Chime string `json:"chime"`
	//Group of devices
	Group string `json:"group"`
	//If the default chime of each device will be played
	DefaultChime bool `json:"default_chime"`
	//Color of the led as HEX
	LEDColor string `json:"led_color"`
}
