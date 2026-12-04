package main

import (
	"net/http"
	"os"
	"server/events"
	"server/features/bell"
	"server/features/chimes"
	"server/features/device"
	"server/features/doorbell"
	"server/features/groups"
	"server/features/instant_buttons"
	"server/features/spotify"
	"server/features/update"
	"server/plugins"
	"server/shared"
	"server/utils"
	"time"

	"github.com/charmbracelet/log"
)

var logger = log.NewWithOptions(os.Stderr, log.Options{
	ReportTimestamp: true,
	TimeFormat:      time.DateTime,
	Prefix:          "main",
})

func main() {
	if !utils.FileExists(utils.Paths.BaseDir) {
		utils.GenerateServerDefaults()
	}

	logger.Info("Latest version running")

	plugins.Init()
	events.Global = plugins.Instance()
	plugins.Instance().LoadPlugins(utils.Paths.Plugins)

	//TODO : Patch InitDB on macos (cannot access to the database)
	utils.InitDB()

	utils.Database.AutoMigrate(&shared.Doorbell{}, &device.Device{}, &groups.Group{}, &bell.Alarm{}, &chimes.Chime{})

	go bell.StartAlarmChecker(utils.Database)

	events.Global.Emit("onInit")

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(utils.Paths.BaseDir))))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("Hello World")) })

	http.HandleFunc("/update", update.HandleTriggerUpdate)
	//Chimes
	http.HandleFunc("/chime", chimes.Handler(utils.Database))

	//Doorbell
	http.HandleFunc("/doorbell", doorbell.Handler(utils.Database))

	//Commands
	http.HandleFunc("/play", device.PlayHandler(utils.Database, true))
	http.HandleFunc("/play-default", device.PlayHandler(utils.Database, false))
	http.HandleFunc("/test", device.PlayHandler(utils.Database, false))

	//Groups
	http.HandleFunc("/groups/name", groups.GetGroupsName(utils.Database))
	http.HandleFunc("/group", groups.GetGroups(utils.Database))
	http.HandleFunc("/groups/add", groups.AddNew(utils.Database))

	//Devices
	http.HandleFunc("/device", device.Handler(utils.Database))

	//Bell
	http.HandleFunc("/bell", bell.Handler(utils.Database))

	//Instant_buttons
	http.HandleFunc("/instant_buttons/", instant_buttons.GetHandler(utils.Database))

	//Spotify
	http.HandleFunc("/spotify", spotify.Handler())

	logger.Info("Latest server loaded")
	logger.Info("Server started", "adress", "http://localhost:8080")

	logger.Info(http.ListenAndServe(":8080", nil))

}
