package models

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"server/utils"
)

type Group struct {
	Name    string   `json:"name"`
	Devices []string `json:"devices"`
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

func (groups *Groups) GetGroups(w http.ResponseWriter, r *http.Request) {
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
