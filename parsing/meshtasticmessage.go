package parsing

import "fmt"

type MeshtasticMessage struct {
	Channel  int
	Sender   int
	Reciever int
	Message  string
}

// Create a formated Discord message.
func (m MeshtasticMessage) GenerateDiscordMessage() string {
	return fmt.Sprintf("## Message Recieved!\n**Channel:** %v\n**Sender:** %v\n**Reciever:** %v\n**Message:** %v", m.Channel, m.Sender, m.Reciever, m.Message)
}
