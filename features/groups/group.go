package groups

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"server/utils"

	"gorm.io/gorm"
)

type Group struct {
	Name string `json:"name" gorm:"unique; not null"`
	//Tab of devices as an IP Adr
	Devices []string `gorm:"serializer:json" json:"devices"`
	Id      string   `json:"id"`
}

type Groups struct {
	Groups []Group `json:"groups"`
}

func AddNew(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Error reading body", http.StatusBadRequest)
			return
		}
		defer r.Body.Close()
		var group Group
		json.Unmarshal(body, &group)

		var count int64
		db.Model(&Group{}).Where("name = ?", group.Name).Count(&count)

		if count > 0 {
			http.Error(w, "Group already exists", http.StatusBadRequest)
			return
		}

		db.Create(&group)
	}
}

func ReadGroups() Groups {
	var groups []Group

	data, err := os.ReadFile(utils.Paths.GetConfigPath("groups.json"))
	if err != nil {
		log.Printf("Error reading groups.json: %v\n", err)
		return Groups{}
	}
	err = json.Unmarshal(data, &groups)
	if err != nil {
		log.Printf("Error reading groups.json: %v\n", err)
		return Groups{}
	}

	return Groups{Groups: groups}
}

func GetGroupsName(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var groups []Group
		db.Find(&groups)
		names := make([]string, 0, len(groups))
		for _, group := range groups {
			names = append(names, group.Name)
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(names); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
}

func GetGroups(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var groups []Group
		db.Find(&groups)

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		json.NewEncoder(w).Encode(groups)
	}
}
