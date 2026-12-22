package cmd

import (
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/rs/zerolog"
	log "github.com/rs/zerolog/log"

	"mozarthella/go-meshtastic-agent/radioconn"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	rootCmd = &cobra.Command{
		Use:     "meshtastic_agent",
		Short:   "An agent for meshtastic",
		Version: GetVersion(),
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if CfgFile != "" {
				viper.SetConfigFile(CfgFile)
				if err := viper.ReadInConfig(); err != nil {
					log.Error().Msgf("Error while reading the config file at: %v", viper.GetString(Config))
					return err
				}
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return mainRun()
		},
	}

	commit string
	tag    string

	CfgFile string
)

func GetVersion() string {
	return fmt.Sprintf("%s (%s)", tag, commit)
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVar(&CfgFile, Config, "", "Optional configuration from a `YAML_FILE`")
	rootCmd.PersistentFlags().Bool(JsonLog, false, "Output logs in JSON format")
	rootCmd.PersistentFlags().String(RadioDevPath, "", "Path to the radio (usualy in /dev)")
	rootCmd.PersistentFlags().String(Message, "", "A message to be sended over the network")
	rootCmd.PersistentFlags().Bool(Debug, false, "Get debug logs")

	rootCmd.MarkFlagsOneRequired(RadioDevPath, Message)

	err := viper.BindPFlags(rootCmd.PersistentFlags())
	if err != nil {
		log.Fatal().Msgf("An error has occured : %v", err)
	}
}

func mainRun() error {
	if !viper.GetBool(JsonLog) {
		log.Logger = log.Output(zerolog.ConsoleWriter{
			Out:        os.Stderr,
			TimeFormat: time.RFC3339,
		})
	}

	if viper.GetBool(Debug) {
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	} else {
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	}

	errConn := radioconn.Connect(viper.GetString(RadioDevPath))
	if errConn != nil {
		log.Fatal().Msgf("An error has occured : %v", errConn)
	}
	log.Info().Msgf("Radio OK!")
	defer radioconn.Radio.Close()

	//? Send Message
	// errSendMessage := radioconn.SendMessage(viper.GetString(Message))
	// if errSendMessage != nil {
	// 	log.Fatal().Msgf("An error has occured : %v", errConn)
	// }
	// log.Info().Msgf("Message sended!")

	// radioconn.GetMessage()
	// errGetMessage := radioconn.GetMessage()
	// if errGetMessage != nil {
	// 	log.Fatal().Msgf("An error has occured : %v", errConn)
	// }
	// log.Info().Msgf("Message recieved!")

	var wg sync.WaitGroup

	wg.Add(2)
	go radioconn.GetMessage()
	// go radioconn.SendMessage(viper.GetString(Message))

	//? WTF
	// group := errgroup.New()
	// return group.Wait()

	// temp fix

	wg.Wait()
	return nil
}
