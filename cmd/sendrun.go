package cmd

import (
	"fmt"
	"mozarthella/go-meshtastic-agent/parsing"
	"mozarthella/go-meshtastic-agent/radioconn"
	"os"
	"time"

	"github.com/rs/zerolog"
	log "github.com/rs/zerolog/log"
	"github.com/spf13/viper"
)

func sendRun() error {
	log.Logger = log.Output(zerolog.ConsoleWriter{
		Out:        os.Stderr,
		TimeFormat: time.RFC3339,
	})

	if viper.GetString(Message) == "" {
		return fmt.Errorf("No message was provided")
	}

	packet := parsing.MeshtasticMessage{
		Message:  viper.GetString(Message),
		Receiver: int64(viper.GetInt(Receiver)),
		Channel:  int64(viper.GetInt(Channel)),
	}

	errConn := radioconn.Connect(viper.GetString(RadioDevPath))
	if errConn != nil {
		return errConn
	}
	defer radioconn.Radio.Close()

	errSend := radioconn.SendMessage(packet)
	if errSend != nil {
		return errSend
	}

	return nil
}
