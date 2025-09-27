package main

import (
	"net/http"
	"server/features"
	"server/utils"
)

// var logger = log.New(os.Stdout, "domophone: ", log.LstdFlags)
var logger = utils.NewLogger("MAIN")
var groups = features.ReadGroups()
var alarms = features.ReadAlarms()
var devices = features.ReadDevicesConfig()

func main() {
	//dirs := GetServerPaths()
	if !utils.FileExists(utils.Paths.BaseDir) {
		utils.GenerateServerDefaults()
	}

	go features.StartAlarmChecker(alarms, &devices)
	logger.Info("Loaded alarms:", len(alarms.Alarms))

	//utils.AddDeviceEntry("192.168.0.100")
	//
	//newD := utils.Device{
	//	IpAdr:  "192.168.0.100",
	//	Volume: "1.0",
	//	Name:   "test",
	//	Groups: []string{},
	//}
	//
	//devices.AddNew(newD)

	//utils.WriteJSONFile(utils.Paths.GetDataPath("alarms.json"), []string{})

	http.HandleFunc("/chimes", utils.GetChimes)
	http.HandleFunc("/upload", utils.UploadChime)
	http.HandleFunc("/delete-chime", utils.DeleteChimeHandler)

	http.HandleFunc("/update-doorbell", features.UpdateDoorbellSettings)
	http.HandleFunc("/get-dconfig", utils.GetDoorbellConfig)

	http.HandleFunc("/play", features.PlayHandler(&devices, true))
	http.HandleFunc("/play-default", features.PlayHandler(&devices, false))

	http.HandleFunc("/groups/name", groups.GetGroupsName)
	http.HandleFunc("/groups", features.GetGroups)

	http.HandleFunc("/devices", features.GetDevices)
	http.HandleFunc("/devices/type", devices.FindDevicesByType())
	http.HandleFunc("/devices/register", devices.AddNew)

	http.HandleFunc("/alarms", features.GetAlarms)
	http.HandleFunc("/alarms/add", alarms.AddNew)
	//http.Handle("/alarms/rem", nil)

	logger.Warn("Starting server at port http://localhost:8080")

	//groups.AddNew(models.Group{
	//	Name:    "Group2",
	//	Devices: []string{"Device3", "Device4", "Device5", "Device6"},
	//})

	logger.Success(http.ListenAndServe(":8080", nil))

}
