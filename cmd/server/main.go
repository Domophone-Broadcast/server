package main

import (
	"net/http"
	"server/features/bell"
	"server/features/device"
	"server/features/doorbell"
	"server/features/groups"
	"server/shared"
	"server/utils"
)

var (
	logger = utils.NewLogger("MAIN")
)

// var logger = log.New(os.Stdout, "domophone: ", log.LstdFlags)

func main() {
	utils.Database.AutoMigrate(&shared.Doorbell{}, &device.Device{}, &groups.Group{}, &bell.Alarm{})

	var alarms []bell.Alarm
	utils.Database.Find(&alarms)

	if !utils.FileExists(utils.Paths.BaseDir) {
		utils.GenerateServerDefaults()
	}

	go bell.StartAlarmChecker(utils.Database)
	logger.Info("Loaded alarms:", len(alarms))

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

	/*/Chimes
	http.HandleFunc("/chimes", utils.GetChimes)
	http.HandleFunc("/upload", utils.UploadChime)
	http.HandleFunc("/delete-chime", utils.DeleteChimeHandler)*/

	//Doorbell
	http.HandleFunc("/update-doorbell", doorbell.UpdateDoorbellSettings(utils.Database))
	http.HandleFunc("/get-dconfig", utils.GetDoorbellConfig(utils.Database))

	//Commands
	http.HandleFunc("/play", device.PlayHandler(utils.Database, true))
	http.HandleFunc("/play-default", device.PlayHandler(utils.Database, false))

	//Groups
	http.HandleFunc("/groups/name", groups.GetGroupsName(utils.Database))
	http.HandleFunc("/groups", groups.GetGroups(utils.Database))
	http.HandleFunc("/groups/add", groups.AddNew(utils.Database))

	//Devices
	http.HandleFunc("/devices", device.GetDevices(utils.Database))
	http.HandleFunc("/devices/register", device.AddNew(utils.Database))

	//Bell
	http.HandleFunc("/alarms", bell.GetAlarms(utils.Database))
	http.HandleFunc("/alarms/add", bell.AddNew(utils.Database))
	//http.HandleFunc("/alarms/rem", nil)

	logger.Success("Starting server at port http://localhost:8080")

	logger.Success(http.ListenAndServe(":8080", nil))

}
