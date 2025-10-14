package bell

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"server/features"
	"server/features/device"
	"server/utils"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Alarm struct {
	Name     string `json:"name"`
	Hour     int    `json:"hour"`
	Min      int    `json:"min"`
	Weekdays []int  `gorm:"serializer:json" json:"weekdays"`
	Chime    string `json:"chime"`
	ID       string `json:"id"`
}

type BellFeatureConfig struct {
	Chime     string `json:"chime"`
	IsEnabled bool   `json:"isEnabled"`
	//Broadcasting group
	Group string `json:"group"`
	//If the default chime of each device will be played
	DefaultChime bool `json:"defaultChime"`
}

type Alarms struct {
	Alarms []Alarm `json:"alarms"`
}

// POST AddNew
func (alarms *Alarms) AddNew(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error reading body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var alarm Alarm

	err = json.Unmarshal(body, &alarm)
	if err != nil {
		http.Error(w, "Error parsing body", http.StatusBadRequest)
		return
	}
	alarm.ID = uuid.New().String()

	alarms.Alarms = append(alarms.Alarms, alarm)

	utils.WriteJSONFile(utils.Paths.GetDataPath("alarm.json"), &alarms.Alarms)
	log.Printf("Added alarm %s to server with time : %s:%s", alarm.Name, alarm.Hour, alarm.Min)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("New alarm added to server"))
}

// TODO write this \/
func (alarms *Alarms) Remove(name string) {}

func ReadAlarms() *Alarms {
	var alarms []Alarm

	data, err := os.ReadFile(utils.Paths.GetDataPath(features.AlarmsFile))
	if err != nil {
		log.Printf("Error reading alarm.json: %v\n", err)
		return &Alarms{}
	}
	err = json.Unmarshal(data, &alarms)
	if err != nil {
		log.Printf("Error reading alarm.json: %v\n", err)
		return &Alarms{}
	}

	return &Alarms{Alarms: alarms}
}

func checkAlarms(alarms []Alarm, devices []device.Device) {
	now := time.Now()
	hour, min := now.Hour(), now.Minute()
	weekday := int(now.Weekday())

	tickerLogger.Infof("Check at %02d:%02d (day %d) - %d alarms loaded", hour, min, weekday, len(alarms))

	for _, alarm := range alarms {
		if alarm.Hour == hour && alarm.Min == min {
			for _, day := range alarm.Weekdays {
				if day == weekday {
					logger.Success("Playing: %s", alarm.Name)
					if alarm.Chime != "" {
						device.Play(devices, alarm.Chime)
					}
					device.PlayWithDefaultAudio(devices)
					break
				}
			}
		}
	}
}

func StartAlarmChecker(db *gorm.DB) {
	logger.Info("Starting alarm checker...")
	now := time.Now()
	nextMinute := now.Truncate(time.Minute).Add(time.Minute)
	time.Sleep(nextMinute.Sub(now))
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		var alarms []Alarm
		var ldevices []device.Device

		if err := db.Find(&alarms).Error; err != nil {
			logger.Errorf("Failed to fetch alarms: %v", err)
			continue
		}

		if err := db.Find(&ldevices).Error; err != nil {
			logger.Errorf("Failed to fetch devices: %v", err)
			continue
		}

		checkAlarms(alarms, ldevices)
	}
}

func GetAlarms(w http.ResponseWriter, r *http.Request) {
	data, err := os.ReadFile(filepath.Join(utils.Paths.GetDataPath(features.AlarmsFile)))
	if err != nil {
		http.Error(w, "Error reading alarms file.", http.StatusInternalServerError)
	}

	var alarms []Alarm
	if err := json.Unmarshal(data, &alarms); err != nil {
		http.Error(w, "Error parsing alarm.json", http.StatusInternalServerError)
		logger.Errorf("Error parsing alarm.json: %v\n", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Write(data)

}
