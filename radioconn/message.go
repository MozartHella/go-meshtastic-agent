package radioconn

import (
	"context"
	"fmt"
	"mozarthella/go-meshtastic-agent/discord"
	"mozarthella/go-meshtastic-agent/parsing"
	"time"

	"github.com/lmatte7/gomesh/github.com/meshtastic/gomeshproto"
	log "github.com/rs/zerolog/log"
)

// Send a message on the Meshtastic network
func SendMessage(ctx context.Context, message string) error {
	errCounter := 0
	for {
		errSendMessage := Radio.SendTextMessage(message, 0, 0)
		if errSendMessage != nil {
			log.Error().Msgf("An error has occured : %v", errSendMessage)
			errCounter++
		} else {
			errCounter = 0
		}

		if errCounter >= maxErrorsAllowed {
			return fmt.Errorf("Too much send errors.")
		}

		select {
		case <-ctx.Done():
			log.Debug().Msgf("func SendMessage has recieved stop signal from ctx")
			return nil
		case <-time.After(time.Second * 5):
			// nothing
		}
	}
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
					Channel:  int(packet.GetChannel()),
					Sender:   int(packet.GetFrom()),
					Reciever: int(packet.GetTo()),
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
