package radioconn

import "fmt"

type MeshtasticNodeName struct {
	Short string
	Long  string
	Id    uint32
}

// String shows a node as "Long name (SHORT)", used automatically by %v and %s.
func (n MeshtasticNodeName) String() string {
	if n.Long == n.Short {
		return n.Long // unknown node: both names are its "!xxxxxxxx" id
	}
	return fmt.Sprintf("%s (%s)", n.Long, n.Short)
}

// Save node names with their id.
func lookupNode(id uint32) MeshtasticNodeName {
	if node, ok := MeshtasticNodes[id]; ok && node.Long != "" {
		return node
	}
	hex := fmt.Sprintf("!%08x", id) // Force the lenght of "hex" to be 9 characters (including "!")
	return MeshtasticNodeName{
		Id: id,
		Short: hex,
		Long: hex,
	}
}

type MeshtasticMessage struct {
	Channel  int64
	Sender   MeshtasticNodeName
	Receiver int64
	Message  string
}

// Create a formated Discord message.
func (m MeshtasticMessage) GenerateDiscordMessage() string {
	return fmt.Sprintf("## Message Received!\n**Channel:** %v\n**Sender:** %v\n**Message:** %v", m.Channel, m.Sender.String(), m.Message)
}
//TODO: Change the message with the new MeshtasticNodeName's values