package utils

import (
	"bytes"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

var logger = NewLogger("UTILS")

// Routes to use in http request to Domophone devices
const (
	// SelectAudio to play a specific audio file
	SelectAudio = "/play?file="
	UploadFile  = "/upload"
)

func PingURL(url string) error {
	client := http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		return nil
	}
	return fmt.Errorf(resp.Status)
}

func UploadD1(filePath string, url string) error {
	file, _ := os.Open(filePath)
	defer file.Close()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, _ := writer.CreateFormFile("data", filepath.Base(filePath))
	io.Copy(part, file)
	writer.Close()

	resp, err := http.Post(url, writer.FormDataContentType(), body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	respBody, _ := ioutil.ReadAll(resp.Body)
	logger.Info("Response: ", string(respBody))
	return nil
}

var (
	uploadDir  = Paths.ChimesDir
	chimesFile = Paths.GetConfigPath("chimes.json")
)

func UploadChime(w http.ResponseWriter, r *http.Request) {
	go func() {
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

		chimeName := r.FormValue("chime")
		if chimeName == "" {
			chimeName = handler.Filename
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

		addChimeEntry(chimeName)
		err = UploadD1(Paths.GetChimePath(chimeName), "http://192.168.0.129/upload")
		if err != nil {
			log.Printf("Error uploading chime: %v", err)
			return
		}

		w.WriteHeader(http.StatusOK)
	}()
}

func DeleteChimeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	name := r.URL.Query().Get("name")
	if name == "" {
		http.Error(w, "Parameter 'name' is required", http.StatusBadRequest)
		return
	}

	err := os.Remove(Paths.GetChimePath(name))
	go func() {
		//Start remove on each device
	}()
	if err != nil {
		http.Error(w, "Error removing chime file", http.StatusBadRequest)
	}

	remChimeEntry(name)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Deleted Chime " + name))
	logger.Warn("Deleted Chime " + name)
}

// UpdateDoorbellSettings is Deprecated, use models.UpdateDoorbellSettings instead.
func UpdateDoorbellSettings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	chime := r.URL.Query().Get("chime")
	group := r.URL.Query().Get("group")
	defaultChime := r.URL.Query().Get("default")
	defaultChime_b, _ := strconv.ParseBool(defaultChime)
	ledColor := r.URL.Query().Get("ledcolor")

	UpdateDoorbellJson(chime, group, defaultChime_b, ledColor)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Updated settings of doorbell feature"))

	logger.Warn("#", ledColor)
}
