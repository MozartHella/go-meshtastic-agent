package radioconn

import (
	"time"

	"github.com/lmatte7/gomesh/github.com/meshtastic/gomeshproto"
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
			log.Debug().Msgf("packet: %v", packet)

			if packet == nil {
				continue // Not a Meshtastic packet
			}

			data := packet.GetDecoded()
			log.Debug().Msgf("data: %v", data)

			// Show only when its a message from a Meshtastic node
			if data.GetPortnum() == gomeshproto.PortNum_TEXT_MESSAGE_APP {
				log.Info().Msgf("%v / %s", packet.GetFrom(), data.GetPayload())
				// recivedMessage := fmt.Sprintf("%s", data.GetPayload())
				// ptdrCRigolo(recivedMessage)
				continue
			}

		}
	}
}
