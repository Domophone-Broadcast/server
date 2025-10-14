package main

import (
	"net/http"
	"server/features"
	"server/features/bell"
	"server/features/device"
	doorbell2 "server/features/doorbell"
	groups2 "server/features/groups"
	"server/shared"
	"server/utils"
)

var (
	logger   = utils.NewLogger("MAIN")
	groups   = groups2.ReadGroups()
	alarms   []bell.Alarm
	devices  []device.Device
	doorbell = doorbell2.LoadDoorbellConfig()
)

// var logger = log.New(os.Stdout, "domophone: ", log.LstdFlags)

func main() {
	utils.Database.AutoMigrate(&shared.Doorbell{}, &device.Device{}, &groups2.Group{}, &bell.Alarm{})
	utils.Database.Find(&devices)
	utils.Database.Find(&alarms)

	if !utils.FileExists(utils.Paths.BaseDir) {
		utils.GenerateServerDefaults()
	}

	go bell.StartAlarmChecker(utils.Database)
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

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("Hello World")) })

	//Chimes
	http.HandleFunc("/chimes", utils.GetChimes)
	http.HandleFunc("/upload", utils.UploadChime)
	http.HandleFunc("/delete-chime", utils.DeleteChimeHandler)

	//Doorbell
	http.HandleFunc("/update-doorbell", doorbell2.UpdateDoorbellSettings)
	http.HandleFunc("/get-dconfig", utils.GetDoorbellConfig)

	//Commands
	http.HandleFunc("/play", features.PlayHandler(&devices, true))
	http.HandleFunc("/play-default", features.PlayHandler(&devices, false))

	//Groups
	http.HandleFunc("/groups/name", groups.GetGroupsName)
	http.HandleFunc("/groups", groups2.GetGroups)

	//Devices
	http.HandleFunc("/devices", device.GetDevices)
	http.HandleFunc("/devices/register", device.AddNew(utils.Database))

	//Bell
	http.HandleFunc("/alarms", bell.GetAlarms)
	http.HandleFunc("/alarms/add", alarms.AddNew)
	//http.HandleFunc("/alarms/rem", nil)

	logger.Success("Starting server at port http://localhost:8080")

	logger.Success(http.ListenAndServe(":8080", nil))

}
