package update

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"server/utils"
)

func HandleTriggerUpdate(w http.ResponseWriter, r *http.Request) {
	deviceIp := r.URL.Query().Get("ip")
	url := "https://github.com/Domophone-Broadcast/loudspeaker/releases/latest/download/speaker.bin"
	dir := utils.Paths.BaseDir

	downloadFile(filepath.Join(dir, "speaker.bin"), url)
	logger.Info("Download succeed")

	deviceUpdateUrl := fmt.Sprintf("http://%s/update", deviceIp)
	_, err := http.Get(deviceUpdateUrl)
	if err != nil {
		http.Error(w, "Unable to update this device", http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Device Updated succeed"))
}

func downloadFile(filepath string, url string) error {
	logger.Info("Starting download")
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	_, err = os.Stat(filepath)
	isExists := os.IsNotExist(err)

	if !isExists {
		logger.Warnf("File %s exists", filepath)
		err = os.Remove(filepath)
		if err != nil {
			return err
		}
		logger.Info("Previous bin removed")
	}

	out, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return err
}
