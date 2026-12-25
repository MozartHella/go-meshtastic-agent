package radioconn

import (
	"context"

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
func GetNetworkData(ctx context.Context, discordQueue chan<- string) error {
	log.Info().Msgf("Listening...")
	if discordQueue == nil {
		log.Info().Msgf("No Discord webhook URL provided. Skipping this part...")
	} else {
		log.Info().Msgf("A Discord webhook URL as been provided. All recieved messages will be sended in the webhook")
	}

	// Load the nodes the radio already knows, before the listening loop (only one reader at a time)
	infos, errInfos := Radio.GetRadioInfo()
	if errInfos != nil {
		log.Warn().Err(errInfos).Msg("Known nodes unavailable, senders will be shown by id")
	}
	for _, info := range infos {
		getNodeInfos(info)
	}
	log.Debug().Msgf("%d known nodes", len(MeshtasticNodes))

	for {
		if ctx.Err() != nil {
			log.Debug().Msgf("func radioconn.GetNetworkData has recieved stop signal from ctx")
			return nil
		}

		responses, errGetPackage := Radio.ReadResponse(false)
		if errGetPackage != nil {
			return errGetPackage
		}


		for _, response := range responses {
			// Node announcements: before the "packet == nil" check, which would drop the radio's NodeInfo
			if getNodeInfos(response) {
				continue
			}

			packet := response.GetPacket()
			log.Debug().Msgf("packet: %v", packet)

			if packet == nil {
				continue // Not a Meshtastic packet
			}

			data := packet.GetDecoded()
			log.Debug().Msgf("data: %v", data)

			// When a message is received
			if data.GetPortnum() == gomeshproto.PortNum_TEXT_MESSAGE_APP {
				messageRecieved(packet, data, discordQueue)
				continue
			}
		}
	}
}
