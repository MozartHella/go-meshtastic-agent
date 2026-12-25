package radioconn

import (
	"github.com/lmatte7/gomesh/github.com/meshtastic/gomeshproto"
	log "github.com/rs/zerolog/log"
)

// Send a message on the Meshtastic network
func SendMessage(packet MeshtasticMessage) error {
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

// Actions to do when a message is recieved on the network
func messageRecieved(packet *gomeshproto.MeshPacket, data *gomeshproto.Data, discordQueue chan<- string) {
	msg := MeshtasticMessage{
		Channel:  int64(packet.GetChannel()),
		Sender:   lookupNode(packet.GetFrom()),
		Receiver: int64(packet.GetTo()),
		Message:  string(data.GetPayload()),
	}

	log.Info().Msgf("%s / %s", msg.Sender, msg.Message)

	if discordQueue != nil {
		select {
		case discordQueue <- msg.GenerateDiscordMessage():
		default:
			log.Warn().Msg("Discord queue full, message not relayed")
		}
	}

	// recivedMessage := fmt.Sprintf("%s", data.GetPayload())
	// ptdrCRigolo(recivedMessage)
}
