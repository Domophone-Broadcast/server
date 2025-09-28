package features

import "server/utils"

var logger = utils.NewLogger("MODELS")
var tickerLogger = utils.NewLogger("TICKER")

const (
	AlarmsFile         = "alarm.json"
	ChimesFile         = "chimes.json"
	DoorbellConfigFile = "doorbell.json"
	GroupsFile         = "groups.json"
	DevicesFile        = "devices.json"

	// If the device is a Speaker
	Speaker = "ls"
	//If the device is a Transmitter
	Transmitter = "tm"
)
