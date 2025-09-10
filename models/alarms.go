package models

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"server/utils"
)

type Alarm struct {
	Name     string `json:"name"`
	Hour     int    `json:"hour"`
	Min      int    `json:"min"`
	Weekdays []int  `json:"weekdays"`
	Chime    any    `json:"chime"`
}

type Alarms struct {
	Alarms []Alarm `json:"alarms"`
}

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

	alarms.Alarms = append(alarms.Alarms, alarm)

	utils.WriteJSONFile(utils.Paths.GetDataPath("alarm.json"), &alarms.Alarms)
	log.Printf("Added alarm %s to server with time : %s:%s", alarm.Name, alarm.Hour, alarm.Min)

	w.WriteHeader(http.StatusOK)
}

func (alarms *Alarms) Remove(name string) {}

func ReadAlarms() *Alarms {
	var alarms []Alarm

	data, err := os.ReadFile(utils.Paths.GetConfigPath("groups.json"))
	if err != nil {
		log.Printf("Error reading groups.json: %v\n", err)
		return &Alarms{}
	}
	err = json.Unmarshal(data, &alarms)
	if err != nil {
		log.Printf("Error reading groups.json: %v\n", err)
		return &Alarms{}
	}

	return &Alarms{Alarms: alarms}
}
