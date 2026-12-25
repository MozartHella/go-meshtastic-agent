package radioconn

import (
	"context"
	"fmt"

	"github.com/lmatte7/gomesh"
	"github.com/lmatte7/gomesh/github.com/meshtastic/gomeshproto"
	log "github.com/rs/zerolog/log"
)

var (
	Radio gomesh.Radio
)

// Connect to the radio via USB Serial
func Connect(radioPath string) error {

	errConRad := Radio.Init(radioPath)
	if errConRad != nil {
		return errConRad
	}

	return nil
}

// Get messages on the Meshtastic network
func GetNetworkData(ctx context.Context, DiscordWebhookUrl string) error {
	log.Info().Msgf("Listening...")
	if DiscordWebhookUrl == "" {
		log.Info().Msgf("No Discord webhook URL provided. Skipping this part...")
	} else {
		log.Info().Msgf("A Discord webhook URL as been provided. All recieved messages will be sended in the webhook")
	}

	for {
		if ctx.Err() != nil {
			log.Debug().Msgf("func GetNetworkData has recieved stop signal from ctx")
			return nil
		}

		responses, errGetPackage := Radio.ReadResponse(false)
		if errGetPackage != nil {
			return errGetPackage
		}


		for _, response := range responses {
			packet := response.GetPacket()
			log.Debug().Msgf("packet: %v", packet)

			if packet == nil {
				continue // Not a Meshtastic packet
			}

			data := packet.GetDecoded()
			log.Debug().Msgf("data: %v", data)

			// When a message is received
			if data.GetPortnum() == gomeshproto.PortNum_TEXT_MESSAGE_APP {
				messageRecieved(packet, data, DiscordWebhookUrl)
				continue
			}
		}
	}
}
