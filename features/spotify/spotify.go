package spotify

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"server/events"
	"server/network"
	"server/utils"
	"time"

	"github.com/charmbracelet/log"
)

var logger = log.NewWithOptions(os.Stderr, log.Options{
	ReportTimestamp: true,
	TimeFormat:      time.DateTime,
	Prefix:          "spotify",
})

var instance *Bridge

const defaultConfigYAML = `device_name: "Domophone Multiroom"
device_type: "speaker"
audio_backend: "pipe"
bitrate: 320
zeroconf_port: 5353
initial_volume: 100
`

func ensureConfig() (string, error) {
	dir := filepath.Join(utils.Paths.BaseDir, "spotify")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}

	cfgPath := filepath.Join(dir, "config.yml")
	if !utils.FileExists(cfgPath) {
		if err := os.WriteFile(cfgPath, []byte(defaultConfigYAML), 0644); err != nil {
			return "", err
		}
		logger.Infof("created default config.yml")
	}

	return dir, nil
}

func resolveBinary() (string, error) {
	if path, err := exec.LookPath("go-librespot"); err == nil {
		return path, nil
	}

	candidates := []string{
		"/opt/homebrew/bin/go-librespot",
		"/usr/local/bin/go-librespot",
	}

	for _, c := range candidates {
		if utils.FileExists(c) {
			return c, nil
		}
	}

	return "", fmt.Errorf("failed to find go-librespot")
}

func StartBridge() {
	cfgDir, err := ensureConfig()
	if err != nil {
		logger.Error("failed to ensure config")
		return
	}

	instance = &Bridge{
		configDir: cfgDir,
		status: Status{
			DeviceName:    "Domophone",
			BroadcastAddr: network.AudioBroadcastAddr.String(),
		},
	}

	for {
		binPath, err := resolveBinary()
		if err != nil {
			//instance.setError(err.Error())
			logger.Warn(err.Error())
			time.Sleep(10 * time.Second)
			continue
		}

		cmd := exec.Command(binPath, "--config_dir", cfgDir)
		cmd.Stderr = os.Stderr

		pcmStream, err := cmd.StdoutPipe()
		if err != nil {
			logger.Error(err.Error())
			time.Sleep(3 * time.Second)
			continue
		}

		if err := cmd.Start(); err != nil {
			logger.Error(err.Error())
		}

		instance.mu.Lock()
		instance.cmd = cmd
		instance.status.Running = true
		instance.status.LastError = ""
		instance.mu.Unlock()

		logger.Infof("bridge started")
		if events.Global != nil {
			events.Global.Emit("onSpotifyReady")
		}

		if err := instance.streamToUDP(pcmStream); err != nil && err != io.EOF {
			//instance.setError(err.Error())
			logger.Warn("Audio stream interrupted", "err", err)
		}

		_ = cmd.Wait()

		instance.mu.Lock()
		instance.cmd = nil
		instance.status.Running = false
		instance.status.Streaming = false
		instance.mu.Unlock()

		time.Sleep(1 * time.Second)
	}
}

func (b *Bridge) streamToUDP(pcmReader io.Reader) error {
	inBuf := make([]byte, SamplesPerPkt*8)
	outPkt := make([]byte, 6+SamplesPerPkt*2)
	outPkt[0] = 'A'
	outPkt[1] = 'U'

	var seq uint32
	ticker := time.NewTicker(PacketInterval)
	defer ticker.Stop()

	for {
		if _, err := io.ReadFull(pcmReader, inBuf); err != nil {
			return err
		}

		b.mu.Lock()
		if !b.status.Streaming {
			b.status.Streaming = true
			logger.Infof("streaming started")
		}
		b.status.PacketsSent++
		b.mu.Unlock()

		binary.BigEndian.PutUint32(outPkt[2:6], seq)
		seq++

		for i := 0; i < SamplesPerPkt; i++ {
			off := i * 8
			l0 := int32(int16(binary.LittleEndian.Uint16(inBuf[off : off+2])))
			r0 := int32(int16(binary.LittleEndian.Uint16(inBuf[off+2 : off+4])))
			l1 := int32(int16(binary.LittleEndian.Uint16(inBuf[off+4 : off+6])))
			r1 := int32(int16(binary.LittleEndian.Uint16(inBuf[off+6 : off+8])))

			mono := int16((l0 + r0 + l1 + r1) / 4)
			binary.LittleEndian.PutUint16(outPkt[6+i*2:8+i*2], uint16(mono))

			<-ticker.C
			_, _ = network.UdpConn.WriteToUDP(outPkt, network.AudioBroadcastAddr)
		}
	}
}

func Handler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if instance == nil {
			http.Error(w, "bridge not initialized", http.StatusServiceUnavailable)
			return
		}

		if r.Method == http.MethodPost && r.URL.Query().Get("action") == "restart" {
			instance.mu.Lock()
			if instance.cmd != nil && instance.cmd.Process != nil {
				_ = instance.cmd.Process.Kill()
			}
			instance.mu.Unlock()
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("OK"))
			return
		}

		instance.mu.RLock()
		st := instance.status
		instance.mu.RUnlock()

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(st)
	}
}
