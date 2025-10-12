package main

import (
	"net/http"
	"server/features"
	"server/shared"
	"server/utils"
)

var (
	logger   = utils.NewLogger("MAIN")
	groups   = features.ReadGroups()
	alarms   = features.ReadAlarms()
	devices  []features.Device
	doorbell = features.LoadDoorbellConfig()
)

// var logger = log.New(os.Stdout, "domophone: ", log.LstdFlags)

func main() {
	utils.Database.AutoMigrate(&shared.Doorbell{}, &features.Device{}, &features.Group{})
	utils.Database.Find(&devices)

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

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("Hello World")) })

	//Chimes
	http.HandleFunc("/chimes", utils.GetChimes)
	http.HandleFunc("/upload", utils.UploadChime)
	http.HandleFunc("/delete-chime", utils.DeleteChimeHandler)

	//Doorbell
	http.HandleFunc("/update-doorbell", features.UpdateDoorbellSettings)
	http.HandleFunc("/get-dconfig", utils.GetDoorbellConfig)

	//Commands
	http.HandleFunc("/play", features.PlayHandler(&devices, true))
	http.HandleFunc("/play-default", features.PlayHandler(&devices, false))

	//Groups
	http.HandleFunc("/groups/name", groups.GetGroupsName)
	http.HandleFunc("/groups", features.GetGroups)

	//Devices
	http.HandleFunc("/devices", features.GetDevices)
	http.HandleFunc("/devices/type", devices.FindDevicesByType())
	http.HandleFunc("/devices/register", devices.AddNew)

	//Bell
	http.HandleFunc("/alarms", features.GetAlarms)
	http.HandleFunc("/alarms/add", alarms.AddNew)
	//http.HandleFunc("/alarms/rem", nil)

	logger.Success("Starting server at port http://localhost:8080")

	logger.Success(http.ListenAndServe(":8080", nil))

}
