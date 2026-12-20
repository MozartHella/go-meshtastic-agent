package radioconn

import (
	"github.com/lmatte7/gomesh"
	log "github.com/rs/zerolog/log"
)

func Connect(radioPath string) error {

	radio := gomesh.Radio{}
	log.Info().Msgf("ici")
	log.Info().Msgf(radioPath)
	errConRad := radio.Init(radioPath)
	log.Info().Msgf("la")

	if errConRad != nil {
		return errConRad
	}

	defer radio.Close()
	return nil
}
