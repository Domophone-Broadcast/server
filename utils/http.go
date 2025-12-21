package utils

import (
	"bytes"
	"fmt"
	"io"
	"io/ioutil"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/charmbracelet/log"
)

const (
	// SelectAudio to play a specific audio file
	SelectAudio = "/play?file="

	// UploadFile for uploading a file on a device
	UploadFile = "/upload"
	DeleteFile = "/delete?file="
)

var (
	// logger for logging in UTILS
	logger = log.NewWithOptions(os.Stderr, log.Options{
		ReportCaller:    true,
		ReportTimestamp: true,
		TimeFormat:      time.Kitchen,
		Prefix:          "utils",
	})

	// uploadDir for the chimes upload directory
	uploadDir = Paths.ChimesDir

	// chimesFile is the file containing all the chimes and their path
	chimesFile = Paths.GetConfigPath("chimes.json")
)

func TriggerGet(url string) error {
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

// UploadDevice for upload a file on a device by it url with his path
func UploadDevice(filePath string, url string) error {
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
	logger.Infof("Response: %v", string(respBody))
	return nil
}

// UpdateDoorbellSettings is Deprecated, use features.UpdateDoorbellSettings instead.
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
