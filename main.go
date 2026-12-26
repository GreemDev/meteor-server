package main

import (
	"meteor-server/pkg/core"
	"meteor-server/pkg/web"
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	log.Logger = log.Output(zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: time.TimeOnly,
	})

	core.Init()
	core.LoadConfig()

	web.Main()
}
