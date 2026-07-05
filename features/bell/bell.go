package bell

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"server/features/device"
	"server/utils"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Alarm struct {
	Name     string    `json:"name"`
	Hour     int       `json:"hour"`
	Min      int       `json:"min"`
	Weekdays []int     `gorm:"serializer:json" json:"weekdays"`
	Chime    string    `json:"chime"`
	ID       uuid.UUID `gorm:"primaryKey" json:"id"`
}

type DeleteForm struct {
	ID uuid.UUID `json:"id"`
}

type BellFeatureConfig struct {
	Chime     string `json:"chime"`
	IsEnabled bool   `json:"isEnabled"`
	//Broadcasting group
	Group string `json:"group"`
	//If the default chime of each device will be played
	DefaultChime bool `json:"defaultChime"`
}

func Handler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, PATCH, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		switch r.Method {
		case http.MethodGet:
			get(db, w, r)
		case http.MethodPost:
			add(db, w, r)
		case http.MethodDelete:
			remove(db, w, r)
		case http.MethodPut, http.MethodPatch:
			//PATCH to edit bell
		case http.MethodOptions:
			w.WriteHeader(http.StatusOK)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}
}

// POST add
func add(db *gorm.DB, w http.ResponseWriter, r *http.Request) {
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

	alarm.ID = uuid.New()

	err = json.Unmarshal(body, &alarm)
	if err != nil {
		http.Error(w, "Error parsing body", http.StatusBadRequest)
		return
	}

	db.Create(&alarm)

	log.Printf("Added alarm %s to server with time : %s:%s and chime : ", alarm.Name, alarm.Hour, alarm.Min, alarm.Chime)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("New alarm added to server"))

}

// DELETE remove an alarm
func remove(db *gorm.DB, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error reading body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var form DeleteForm
	json.Unmarshal(body, &form)

	db.Where("id = ?", form.ID).Delete(&Alarm{})

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Deleted alarm with id  " + form.ID.String()))

}

func patch(db *gorm.DB, w http.ResponseWriter, r *http.Request) {
	//TODO
}

func checkAlarms(alarms []Alarm) {
	now := time.Now()
	hour, min := now.Hour(), now.Minute()
	weekday := int(now.Weekday())

	tickerLogger.Infof("Check at %02d:%02d (day %d) - %d alarms loaded", hour, min, weekday, len(alarms))

	for _, alarm := range alarms {
		if alarm.Hour == hour && alarm.Min == min {
			for _, day := range alarm.Weekdays {
				if day == weekday {
					logger.Infof("Playing: %d with chime %d", alarm.Name, alarm.Chime)
					if alarm.Chime != "" {
						device.PlayHandlerNoHTTP(utils.Database, alarm.Chime)
					} else {
						device.PlayHandlerNoHTTP(utils.Database, "")
					}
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

		checkAlarms(alarms)
	}
}

func get(db *gorm.DB, w http.ResponseWriter, r *http.Request) {
	var alarms []Alarm

	db.Find(&alarms)

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(alarms)

}
