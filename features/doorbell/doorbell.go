package doorbell

import (
	"encoding/json"
	"io"
	"net/http"
	"server/shared"

	"gorm.io/gorm"
)

func Handler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, PATCH")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		switch r.Method {
		case http.MethodGet:
			get(db, w, r)
		case http.MethodPatch:
			patch(db, w, r)
		}
	}
}

func patch(db *gorm.DB, w http.ResponseWriter, r *http.Request) {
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

	db.Model(&doorbell).Where("id = ?", 1).Updates(doorbell)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Updated settings of doorbell feature"))
}

func get(db *gorm.DB, w http.ResponseWriter, r *http.Request) {
	var config shared.Doorbell
	db.Find(&config)

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(config)
}

func LoadDoorbellConfig(db *gorm.DB) shared.Doorbell {

	var config shared.Doorbell
	db.Find(&config)
	logger.Info("Loaded doorbell config")

	return config
}
