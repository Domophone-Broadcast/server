package main

import (
	"net/http"
	"os"
	"server/features/bell"
	"server/features/chimes"
	"server/features/device"
	"server/features/doorbell"
	"server/features/groups"
	"server/shared"
	"server/utils"
	"time"

	"github.com/charmbracelet/log"
)

var logger = log.NewWithOptions(os.Stderr, log.Options{
	ReportCaller:    true,
	ReportTimestamp: true,
	TimeFormat:      time.Kitchen,
	Prefix:          "main",
})

func main() {

	if !utils.FileExists(utils.Paths.BaseDir) {
		utils.GenerateServerDefaults()
	}

	//TODO : Patch InitDB on macos (cannot access to the database)
	utils.InitDB()

	utils.Database.AutoMigrate(&shared.Doorbell{}, &device.Device{}, &groups.Group{}, &bell.Alarm{}, &chimes.Chime{})

	go bell.StartAlarmChecker(utils.Database)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("Hello World")) })

	//Chimes
	http.HandleFunc("/chimes", chimes.Get(utils.Database))
	http.HandleFunc("/upload", chimes.UploadChime(utils.Database))
	http.HandleFunc("/delete-chime", chimes.Delete(utils.Database))

	//Doorbell
	http.HandleFunc("/update-doorbell", doorbell.UpdateDoorbellSettings(utils.Database))
	http.HandleFunc("/get-dconfig", utils.GetDoorbellConfig(utils.Database))

	//Commands
	http.HandleFunc("/play", device.PlayHandler(utils.Database, true))
	http.HandleFunc("/play-default", device.PlayHandler(utils.Database, false))
	http.HandleFunc("/test", device.PlayHandler(utils.Database, false))

	//Groups
	http.HandleFunc("/groups/name", groups.GetGroupsName(utils.Database))
	http.HandleFunc("/groups", groups.GetGroups(utils.Database))
	http.HandleFunc("/groups/add", groups.AddNew(utils.Database))

	//Devices
	http.HandleFunc("/devices", device.GetDevices(utils.Database))
	http.HandleFunc("/devices/register", device.AddNew(utils.Database))

	//Bell
	http.HandleFunc("/alarms", bell.Handler(utils.Database))

	logger.Info("Server started", "adress", "http://localhost:8080")

	logger.Info(http.ListenAndServe(":8080", nil))

}
