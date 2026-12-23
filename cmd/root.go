package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/rs/zerolog"
	log "github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	rootCmd = &cobra.Command{
		Use:           "meshtastic_agent",
		Short:         "Start the agent",
		SilenceErrors: true,
		Version:       GetVersion(),
		SilenceUsage:  true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			// Bind only the flags of the command being run (its own + inherited ones),
			// so two commands can use the same flag name without overwriting each other in Viper.
			if err := viper.BindPFlags(cmd.Flags()); err != nil {
				return fmt.Errorf("binding flags: %w", err)
			}

			if CfgFile != "" {
				viper.SetConfigFile(CfgFile)
				if err := viper.ReadInConfig(); err != nil {
					return fmt.Errorf("reading config file %s: %w", CfgFile, err)
				}
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return agentRun()
		},
	}

	sendCmd = &cobra.Command{
		Use:           "send",
		Short:         "Send a message into the Meshtastic network",
		SilenceErrors: true,
		PreRun: func(cmd *cobra.Command, args []string) {
			log.Logger = log.Output(zerolog.ConsoleWriter{
				Out:        os.Stderr,
				TimeFormat: time.RFC3339,
			})
		},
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
	// Flags shared by every command
	rootCmd.PersistentFlags().StringVar(&CfgFile, Config, "", "Optional configuration from a `YAML_FILE`")
	rootCmd.PersistentFlags().Bool(JsonLog, false, "Output logs in JSON format")
	rootCmd.PersistentFlags().String(RadioDevPath, "", "Path to the radio (usually in /dev)")
	rootCmd.PersistentFlags().Bool(Debug, false, "Get debug logs")
	rootCmd.MarkPersistentFlagRequired(RadioDevPath)
	// if err := rootCmd.MarkPersistentFlagRequired(RadioDevPath); err != nil {
	// 	panic(err)
	// }

	// Flags for the send command
	sendCmd.Flags().String(Message, "", "A message to be sent over the network")
	sendCmd.Flags().Int(Channel, 0, "The channel to send the message on")
	sendCmd.Flags().Int(Receiver, 0, "The receiver of the message (0 = everyone)")
	sendCmd.MarkFlagRequired(Message)
	// if err := sendCmd.MarkFlagRequired(Message); err != nil {
	// 	panic(err)
	// }

	//TODO: Show in debug all defined flags

	rootCmd.AddCommand(sendCmd)
}
