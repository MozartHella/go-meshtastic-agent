package main

import (
	"mozarthella/go-meshtastic-agent/cmd"

	log "github.com/rs/zerolog/log"
)

func main() {
	if err := cmd.Execute(); err != nil {
		log.Fatal().Msgf("An error has occured: %v", err)
	}

}
