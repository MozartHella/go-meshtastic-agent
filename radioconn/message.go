package radioconn

import (
	log "github.com/rs/zerolog/log"
)

func SendMessage(message string) error {
	errSendMessage := Radio.SendTextMessage(message, 0, 0)
	if errSendMessage != nil {
		return errSendMessage
	}

	return nil
}

func GetMessage() {
	log.Info().Msgf("Listening...")
	for {

		// responses, errGetPackage := Radio.ReadResponse(false)
		responses, _ := Radio.ReadResponse(false)
		// if errGetPackage != nil {
		// 	return errGetPackage
		// }

		for _, response := range responses {
			packet := response.GetPacket()
			data := packet.GetDecoded()

			log.Info().Msgf("%v / %s", packet.GetFrom(), data.GetPayload())

		}
	}
	// return nil
}
