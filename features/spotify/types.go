package spotify

import (
	"os/exec"
	"sync"
	"time"
)

const (
	AudioPort      = 8081
	SamplesPerPkt  = 512
	PacketInterval = time.Duration(SamplesPerPkt) * time.Second / 22050
)

type Status struct {
	Running       bool   `json:"running"`
	Streaming     bool   `json:"streaming"`
	DeviceName    string `json:"device_name"`
	BroadcastAddr string `json:"broadcast_addr"`
	PacketsSent   uint64 `json:"packets_sent"`
	LastError     string `json:"last_error,omitempty"`
}

type Bridge struct {
	mu        sync.RWMutex
	cmd       *exec.Cmd
	configDir string
	status    Status
}
