package parsing

import "fmt"

type MeshtasticMessage struct {
	Channel  int64
	Sender   int64
	Receiver int64
	Message  string
}

// Create a formated Discord message.
func (m MeshtasticMessage) GenerateDiscordMessage() string {
	return fmt.Sprintf("## Message Recieved!\n**Channel:** %v\n**Sender:** %v\n**Receiver:** %v\n**Message:** %v", m.Channel, m.Sender, m.Receiver, m.Message)
}
