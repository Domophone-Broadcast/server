package shared

type Doorbell struct {
	Chime        string `json:"chime"`
	Group        string `json:"group"`
	DefaultChime bool   `json:"default_chime"`
	LEDColor     string `json:"led_color"`
}
