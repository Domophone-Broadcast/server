package doorbell

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"server/shared"
	"server/utils"
)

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

	var doorbell shared.Doorbell
	err = json.Unmarshal(body, &doorbell)
	if err != nil {
		http.Error(w, "Error parsing body", http.StatusBadRequest)
		return
	}

	utils.UpdateDoorbellJson(doorbell.Chime, doorbell.Group, doorbell.DefaultChime, doorbell.LEDColor)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Updated settings of doorbell feature"))
}

func LoadDoorbellConfig() shared.Doorbell {
	Paths := utils.GetServerPaths()
	dlogger := utils.NewLogger("DOORBELL")
	data, err := os.ReadFile(filepath.Join(Paths.GetConfigPath("doorbell.json")))
	if err != nil {
		logger.Errorf("Error reading doorbell.json: %v\n", err)
	}

	var config shared.Doorbell
	if err := json.Unmarshal(data, &config); err != nil {
		logger.Errorf("Error parsing doorbell.json: %v\n", err)
	}
	dlogger.Info("Loaded doorbell config")

	return config
}
