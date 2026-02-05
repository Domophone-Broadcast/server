package chimes

import (
	"os"
	"server/utils"
	"time"

	"github.com/charmbracelet/log"
)

var logger = log.NewWithOptions(os.Stderr, log.Options{
	ReportTimestamp: true,
	TimeFormat:      time.DateTime,
	Prefix:          "chimes",
})

var uploadDir = utils.Paths.ChimesDir
