package main

import (
	"log"
	"net/http"
	"server/utils"
)

var devices = utils.ReadDevicesConfig()

// var logger = log.New(os.Stdout, "domophone: ", log.LstdFlags)
var logger = utils.NewLogger("MAIN")

func main() {
	//dirs := GetServerPaths()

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
	http.HandleFunc("/update-doorbell", utils.UpdateDoorbellSettings)
	http.HandleFunc("/get-dconfig", utils.GetDoorbellConfig)

	logger.Warn("Starting server at port 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))

}
