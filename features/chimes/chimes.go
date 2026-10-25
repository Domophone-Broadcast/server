package chimes

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"server/features/device"
	"server/utils"

	"gorm.io/gorm"
)

type Chime struct {
	Name string `json:"name"`
	Path string `json:"path"`
	ID   uint   `gorm:"primaryKey;autoincrement" json:"id"`
}

func Handler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, PATCH, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		switch r.Method {
		case http.MethodGet:
			Get(db, w, r)
		case http.MethodPost:
			UploadChime(db, w, r)
		case http.MethodPatch:
		case http.MethodDelete:
			Delete(db, w, r)
		}
	}
}

func UploadChime(db *gorm.DB, w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	logger.Info("Start uploading chime on devices and server.")

	err := r.ParseMultipartForm(32 << 20)
	if err != nil {
		http.Error(w, "Error parsing form", http.StatusBadRequest)
		return
	}

	file, handler, err := r.FormFile("chime")
	if err != nil {
		http.Error(w, "Error recup form", http.StatusBadRequest)
		return
	}
	defer file.Close()

	var chime Chime

	chime.Name = r.FormValue("chime")
	if chime.Name == "" {
		chime.Name = handler.Filename
	}

	filePath := filepath.Join(uploadDir, handler.Filename)
	dst, err := os.Create(filePath)
	if err != nil {
		http.Error(w, "Error creating file", http.StatusBadRequest)
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		http.Error(w, "Error saving file", http.StatusBadRequest)
		return
	}

	chime.Path = filePath

	db.Create(&chime)

	err = device.Upload(db, utils.Paths.GetChimePath(chime.Name))

	if err != nil {
		logger.Errorf("Error uploading chime: %v", err)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func Get(db *gorm.DB, w http.ResponseWriter, r *http.Request) {
	var chimes []Chime
	db.Find(&chimes)
	logger.Infof("Chimes: %v", chimes)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(chimes)
}

func Delete(db *gorm.DB, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error reading body", http.StatusBadRequest)
	}
	defer r.Body.Close()

	var chime Chime

	err = json.Unmarshal(body, &chime)
	if err != nil {
		http.Error(w, "Error parsing body", http.StatusBadRequest)
	}

	var devices []device.Device
	db.Find(&devices)
	device.DeleteFileOnEach(devices, chime.Name)

	filePath := filepath.Join(uploadDir, chime.Name)
	err_rem := os.Remove(filePath)
	if err_rem != nil {
		http.Error(w, "Error removing chime on server", http.StatusInternalServerError)
		logger.Errorf("Error while removing chime %s", chime.Name)
	}

	db.Model(&chime).Delete(chime)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Deleted Chime " + chime.Name))
	logger.Warn("Deleted Chime " + chime.Name)
}
