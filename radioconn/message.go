package radioconn

import (
	"time"

	log "github.com/rs/zerolog/log"
)

func SendMessage(message string) {
	for {
		time.Sleep(time.Second * 5)
		errSendMessage := Radio.SendTextMessage(message, 0, 0)
		if errSendMessage != nil {
			log.Fatal().Msgf("An error has occured : %v", errSendMessage)
		}
	}
}

func GetMessage() {
	log.Info().Msgf("Listening...")
	for {

		responses, errGetPackage := Radio.ReadResponse(false)
		if errGetPackage != nil {
			log.Fatal().Msgf("An error has occured : %v", errGetPackage)
		}

		for _, response := range responses {
			packet := response.GetPacket()
			data := packet.GetDecoded()
			log.Info().Msgf("%v / %s", packet.GetFrom(), data.GetPayload())
		}
	}
}
