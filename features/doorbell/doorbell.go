package doorbell

import (
	"encoding/json"
	"io"
	"net/http"
	"server/shared"
	"server/utils"

	"gorm.io/gorm"
)

func UpdateDoorbellSettings(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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

		db.First(&doorbell)
		db.Model(&doorbell).Updates(doorbell)

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Updated settings of doorbell feature"))
	}
}

func LoadDoorbellConfig(db *gorm.DB) shared.Doorbell {
	dlogger := utils.NewLogger("DOORBELL")

	var config shared.Doorbell
	db.Find(&config)
	dlogger.Info("Loaded doorbell config")

	return config
}
