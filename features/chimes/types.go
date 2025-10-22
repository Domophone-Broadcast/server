package chimes

import (
	"os"
	"server/utils"
	"time"

	"github.com/charmbracelet/log"
)

var logger = log.NewWithOptions(os.Stderr, log.Options{
	ReportCaller:    true,
	ReportTimestamp: true,
	TimeFormat:      time.Kitchen,
	Prefix:          "chimes",
})

var uploadDir = utils.Paths.ChimesDir
