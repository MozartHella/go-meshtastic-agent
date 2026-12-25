package radioconn

import (
	"mozarthella/go-meshtastic-agent/discord"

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

func messageRecieved(packet *gomeshproto.MeshPacket, data *gomeshproto.Data, DiscordWebhookUrl string) {
	msg := MeshtasticMessage{
		Channel:  int64(packet.GetChannel()),
		Sender:   lookupNode(packet.GetFrom()),
		Receiver: int64(packet.GetTo()),
		Message:  string(data.GetPayload()),
	}

	log.Info().Msgf("%v / %s", packet.GetFrom(), data.GetPayload())
	if DiscordWebhookUrl != "" {
		discord.SendMessageToWebhook(DiscordWebhookUrl, msg)
		//TODO: Errors need to be managed
		// err := discord.SendMessageToWebhook(DiscordWebhookUrl, msg)
		// if err != nil {
		// 	return err
		// }
	}

	// recivedMessage := fmt.Sprintf("%s", data.GetPayload())
	// ptdrCRigolo(recivedMessage)
}
