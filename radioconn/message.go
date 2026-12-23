package radioconn

import (
	"context"
	"mozarthella/go-meshtastic-agent/discord"
	"mozarthella/go-meshtastic-agent/parsing"

	"github.com/lmatte7/gomesh/github.com/meshtastic/gomeshproto"
	log "github.com/rs/zerolog/log"
)

// Send a message on the Meshtastic network
func SendMessage(packet parsing.MeshtasticMessage) error {

	errSendMessage := Radio.SendTextMessage(
		packet.Message,
		packet.Receiver,
		packet.Channel,
	)

	if errSendMessage != nil {
		return errSendMessage
	}

	return nil
}

// Get messages on the Meshtastic network
func GetMessage(ctx context.Context, DiscordWebhookUrl string) error {
	log.Info().Msgf("Listening...")
	if DiscordWebhookUrl == "" {
		log.Debug().Msgf("No Discord webhook URL provided. Skipping this part...")
	} else {
		log.Debug().Msgf("A Discord webhook URL as been provided. All recieved messages will be sended in the webhook")
	}

	for {
		if ctx.Err() != nil {
			log.Debug().Msgf("func GetMessage has recieved stop signal from ctx")
			return nil
		}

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
				msg := parsing.MeshtasticMessage{
					Channel:  int64(packet.GetChannel()),
					Sender:   int64(packet.GetFrom()),
					Receiver: int64(packet.GetTo()),
					Message:  string(data.GetPayload()),
				}

				log.Info().Msgf("%v / %s", packet.GetFrom(), data.GetPayload())
				if DiscordWebhookUrl != "" {
					discord.SendMessageToWebhook(DiscordWebhookUrl, msg)
				}

				// recivedMessage := fmt.Sprintf("%s", data.GetPayload())
				// ptdrCRigolo(recivedMessage)
				continue
			}
		}
	}
}
