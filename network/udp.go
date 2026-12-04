package network

import (
	"net"
	"os"
	"time"

	"github.com/charmbracelet/log"
)

var logger = log.NewWithOptions(os.Stderr, log.Options{
	ReportTimestamp: true,
	TimeFormat:      time.DateTime,
	Prefix:          "network",
})

var BroadcastAdrr *net.UDPAddr
var AudioBroadcastAddr *net.UDPAddr
var UdpConn *net.UDPConn

func init() {
	var err error
	BroadcastAdrr, err = net.ResolveUDPAddr("udp", "192.168.0.255:8080")
	if err != nil {
		panic(err)
	}

	AudioBroadcastAddr, err = net.ResolveUDPAddr("udp", "192.168.0.255:8081")
	if err != nil {
		panic(err)
	}

	UdpConn, err = net.ListenUDP("udp", &net.UDPAddr{
		IP:   net.IPv4zero,
		Port: 0,
	})
	if err != nil {
		panic(err)
	}

	logger.Infof("UDP Connection init!")
}
