package utils

import (
	"fmt"
	"net/http"
	"time"
)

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
