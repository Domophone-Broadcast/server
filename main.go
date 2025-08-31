package main

import (
	"net/http"
	"server/commands"
	"server/models"
	"server/utils"
)

// var logger = log.New(os.Stdout, "domophone: ", log.LstdFlags)
var logger = utils.NewLogger("MAIN")
var groups = models.ReadGroups()

func main() {
	//dirs := GetServerPaths()
	var devices = models.ReadDevicesConfig()
	if !utils.FileExists(utils.Paths.BaseDir) {
		utils.GenerateServerDefaults()
	}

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

	http.HandleFunc("/chimes", utils.GetChimes)
	http.HandleFunc("/upload", utils.UploadChime)
	http.HandleFunc("/delete-chime", utils.DeleteChimeHandler)

	http.HandleFunc("/update-doorbell", models.UpdateDoorbellSettings)
	http.HandleFunc("/get-dconfig", utils.GetDoorbellConfig)

	http.HandleFunc("/play", commands.PlayHandler(&devices, true))
	http.HandleFunc("/play-default", commands.PlayHandler(&devices, false))

	http.HandleFunc("/groups/name", groups.GetGroupsName)
	http.HandleFunc("/groups", models.GetGroups)

	http.HandleFunc("/devices", models.GetDevices)
	http.HandleFunc("/devices/type", devices.FindDevicesByType())
	http.HandleFunc("/devices/register", devices.AddNew)

	logger.Warn("Starting server at port https://localhost:8080")

	//groups.AddNew(models.Group{
	//	Name:    "Group2",
	//	Devices: []string{"Device3", "Device4", "Device5", "Device6"},
	//})

	logger.Success(http.ListenAndServeTLS(":8080", "localhost+2.pem", "localhost+2-key.pem", nil))

}
