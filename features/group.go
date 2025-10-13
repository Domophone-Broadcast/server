package features

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"server/features/device"
	"server/utils"

	"github.com/google/uuid"
)

type Group struct {
	Name string `json:"name"`
	//Tab of devices as an IP Adr
	Devices []device.Device `gorm:"foreignKey:GroupID" json:"devices"`
	Id      string          `json:"id"`
}

type Groups struct {
	Groups []Group `json:"groups"`
}

func (groups *Groups) AddNew(new Group) {

	for i := range groups.Groups {
		if groups.Groups[i].Name == new.Name {
			groups.Groups[i].Devices = append(groups.Groups[i].Devices, new.Devices...)
			fmt.Println(groups.Groups)
			utils.WriteJSONFile(utils.Paths.GetConfigPath("groups.json"), &groups.Groups)
			log.Println("Added device to existing group.\n")
			return
		}
	}

	new.Id = uuid.New().String()

	groups.Groups = append(groups.Groups, new)

	utils.WriteJSONFile(utils.Paths.GetConfigPath("groups.json"), &groups.Groups)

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

func (groups *Groups) GetGroupsName(w http.ResponseWriter, r *http.Request) {
	names := make([]string, 0, len(groups.Groups))
	for _, group := range groups.Groups {
		names = append(names, group.Name)
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(names); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func GetGroups(w http.ResponseWriter, r *http.Request) {
	data, err := os.ReadFile(filepath.Join(utils.Paths.GetConfigPath("groups.json")))
	if err != nil {
		http.Error(w, "Error reading groups.json", http.StatusInternalServerError)
	}

	var groups []Group
	if err := json.Unmarshal(data, &groups); err != nil {
		http.Error(w, "Error parsing doorbell.json", http.StatusInternalServerError)
		log.Println("Error parsing doorbell.json: %v\n", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Write(data)
}
