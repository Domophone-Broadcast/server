package main

import (
	"log"
	"net/http"
	"server/models"
	"server/utils"
	"time"
)

// var logger = log.New(os.Stdout, "domophone: ", log.LstdFlags)
var logger = utils.NewLogger("MAIN")
var groups = models.ReadGroups()
var alarms = models.ReadAlarms()
var devices = models.ReadDevicesConfig()

func checkAlarms(alarms *models.Alarms) {
	now := time.Now()
	hour, min := now.Hour(), now.Minute()
	weekday := int(now.Weekday())

	log.Printf("Check at %02d:%02d (day %d) - %d alarms loaded", hour, min, weekday, len(alarms.Alarms))

	for _, alarm := range alarms.Alarms {
		if alarm.Hour == hour && alarm.Min == min {
			for _, day := range alarm.Weekdays {
				if day == weekday {
					log.Printf("Playing: %s", alarm.Name)
					if alarm.Chime != nil {
						models.PlayOnDevices(&devices, alarm.Chime.(string))
					}
					models.PlayOnDevicesWithDefaultAudio(&devices)
					break
				}
			}
		}
	}
}

func startAlarmChecker(alarms *models.Alarms) {
	go func() {
		for {
			now := time.Now()
			nextMinute := now.Truncate(time.Minute).Add(time.Minute)
			time.Sleep(nextMinute.Sub(now))

			checkAlarms(alarms)
		}
	}()
}

func main() {
	//dirs := GetServerPaths()
	if !utils.FileExists(utils.Paths.BaseDir) {
		utils.GenerateServerDefaults()
	}

	startAlarmChecker(alarms)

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

	utils.WriteJSONFile(utils.Paths.GetDataPath("alarms.json"), []string{})

	http.HandleFunc("/chimes", utils.GetChimes)
	http.HandleFunc("/upload", utils.UploadChime)
	http.HandleFunc("/delete-chime", utils.DeleteChimeHandler)

	http.HandleFunc("/update-doorbell", models.UpdateDoorbellSettings)
	http.HandleFunc("/get-dconfig", utils.GetDoorbellConfig)

	http.HandleFunc("/play", models.PlayHandler(&devices, true))
	http.HandleFunc("/play-default", models.PlayHandler(&devices, false))

	http.HandleFunc("/groups/name", groups.GetGroupsName)
	http.HandleFunc("/groups", models.GetGroups)

	http.HandleFunc("/devices", models.GetDevices)
	http.HandleFunc("/devices/type", devices.FindDevicesByType())
	http.HandleFunc("/devices/register", devices.AddNew)

	//http.HandleFunc("/alarms", nil)
	http.HandleFunc("/alarms/add", alarms.AddNew)

	logger.Warn("Starting server at port http://localhost:8080")

	//groups.AddNew(models.Group{
	//	Name:    "Group2",
	//	Devices: []string{"Device3", "Device4", "Device5", "Device6"},
	//})

	logger.Success(http.ListenAndServe(":8080", nil))

}
