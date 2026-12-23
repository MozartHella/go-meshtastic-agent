package cmd

import (
	"fmt"
	"mozarthella/go-meshtastic-agent/parsing"
	"mozarthella/go-meshtastic-agent/radioconn"

	"github.com/rs/zerolog/log"
	"github.com/spf13/viper"
)

func sendRun() error {
	if viper.GetString(Message) == "" {
		return fmt.Errorf("No message was provided")
	}

	packet := parsing.MeshtasticMessage{
		Message:  viper.GetString(Message),
		Receiver: int64(viper.GetInt(Receiver)),
		Channel:  int64(viper.GetInt(Channel)),
	}

	log.Debug().Msgf("Connecting to the radio...")
	errConn := radioconn.Connect(viper.GetString(RadioDevPath))
	if errConn != nil {
		log.Debug().Msgf("Radio connection failed")
		return errConn
	}
	defer radioconn.Radio.Close()
	log.Debug().Msgf("Radio connected!")
	
	errSend := radioconn.SendMessage(packet)
	if errSend != nil {
		log.Debug().Msgf("Radio disconnected")
		return errSend
	}
	log.Info().Msgf("Message sended!")

	log.Debug().Msgf("Radio disconnected")
	return nil
}
