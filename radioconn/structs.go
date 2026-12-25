package radioconn

import "fmt"

type MeshtasticNodeName struct {
	Short string
	Long  string
	Id    uint32
}

func lookupNode(id uint32) MeshtasticNodeName {
	if node, ok := MeshtasticNodes[id]; ok && node.Long != "" {
		return node
	}
	hex := fmt.Sprintf("!%08x", id) // Force the lenght of "hex" to be 9 characters (including "!")
	return MeshtasticNodeName{Id: id, Short: hex, Long: hex}
}

type MeshtasticMessage struct {
	Channel  int64
	Sender   MeshtasticNodeName
	Receiver int64
	Message  string
}

// Create a formated Discord message.
func (m MeshtasticMessage) GenerateDiscordMessage() string {
	return fmt.Sprintf("## Message Recieved!\n**Channel:** %v\n**Sender:** %v\n**Message:** %v", m.Channel, m.Sender, m.Message)
}
//TODO: Change the message with the new MeshtasticNodeName's values