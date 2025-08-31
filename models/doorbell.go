package models

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"server/utils"
)

/**
emitter := r.URL.Query().Get("emitter")
chime := r.URL.Query().Get("chime")
group := r.URL.Query().Get("group")
defaultChime := r.URL.Query().Get("default")
defaultChime_b, _ := strconv.ParseBool(defaultChime)
ledColor := r.URL.Query().Get("ledcolor")
*/

type Doorbell struct {
	Emitter      string `json:"emitter"`
	Chime        string `json:"chime"`
	Group        string `json:"group"`
	DefaultChime bool   `json:"default_chime"`
	LEDColor     string `json:"led_color"`
}

func UpdateDoorbellSettings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error reading body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var doorbell Doorbell
	err = json.Unmarshal(body, &doorbell)
	if err != nil {
		http.Error(w, "Error parsing body", http.StatusBadRequest)
		return
	}

	utils.UpdateDoorbellJson(doorbell.Emitter, doorbell.Chime, doorbell.Group, doorbell.DefaultChime, doorbell.LEDColor)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Updated settings of doorbell feature"))
}

func LoadDoorbellConfig() Doorbell {
	Paths := utils.GetServerPaths()
	logger := utils.NewLogger("DOORBELL")
	data, err := os.ReadFile(filepath.Join(Paths.GetConfigPath("doorbell.json")))
	if err != nil {
		logger.Error("Error reading doorbell.json: %v\n", err)
	}

	var config Doorbell
	if err := json.Unmarshal(data, &config); err != nil {
		logger.Error("Error parsing doorbell.json: %v\n", err)
	}

	return config
}
