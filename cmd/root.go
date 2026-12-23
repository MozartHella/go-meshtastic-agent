package cmd

import (
	"fmt"

	log "github.com/rs/zerolog/log"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	rootCmd = &cobra.Command{
		Use:     "run",
		Short:   "Start the agent",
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
			return agentRun()
		},
	}

	sendCmd = &cobra.Command{
		Use:     "send",
		Short:   "Send command into the Meshtastic network",
		Version: GetVersion(),
		RunE: func(cmd *cobra.Command, args []string) error {
			return sendRun()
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
	// Flags for the agent
	rootCmd.PersistentFlags().StringVar(&CfgFile, Config, "", "Optional configuration from a `YAML_FILE`")
	rootCmd.PersistentFlags().Bool(JsonLog, false, "Output logs in JSON format")
	rootCmd.PersistentFlags().String(RadioDevPath, "", "Path to the radio (usualy in /dev)")
	rootCmd.PersistentFlags().Bool(Debug, false, "Get debug logs")
	rootCmd.MarkFlagsOneRequired(RadioDevPath)
	
	// Flags for the cli
	sendCmd.PersistentFlags().String(RadioDevPath, "", "Path to the radio (usualy in /dev)")
	sendCmd.PersistentFlags().String(Message, "", "A message to be sended over the network")
	sendCmd.PersistentFlags().Int(Channel, 0, "The channel to send the message (Default 0)")
	sendCmd.PersistentFlags().Int(Receiver, 0, "The reciever of the message (Default 0)")
	sendCmd.MarkFlagsOneRequired(RadioDevPath, Message)

	//TODO: Show in debug all defined flags
	
	errRoot := viper.BindPFlags(rootCmd.PersistentFlags())
	if errRoot != nil {
		log.Fatal().Msgf("An error has occured : %v", errRoot)
	}
	errSend := viper.BindPFlags(sendCmd.PersistentFlags())
	if errSend != nil {
		log.Fatal().Msgf("An error has occured : %v", errSend)
	}

	rootCmd.AddCommand(sendCmd)
}
