package cmd

import (
	"context"
	"fmt"
	"mozarthella/go-meshtastic-agent/discord"
	"mozarthella/go-meshtastic-agent/radioconn"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rs/zerolog"
	log "github.com/rs/zerolog/log"
	"github.com/spf13/viper"
	"github.com/tomcz/gotools/errgroup"
)

func agentRun() error {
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
		return fmt.Errorf("connexion radio : %w", errConn)
	}
	log.Info().Msgf("Radio OK!")
	defer radioconn.Radio.Close()

	sigCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	group, ctx := errgroup.NewContext(sigCtx)

	// Discord queue (prevent loop lib calling)
	var discordQueue chan string
	if webhookURL := os.Getenv(DiscordWebhookUrl); webhookURL != "" {
		discordQueue = make(chan string, 50)
		group.Go(func() error { return discord.Worker(ctx, webhookURL, discordQueue) })
	}

	group.Go(func() error { return radioconn.GetNetworkData(ctx, discordQueue) })

	return group.Wait()
}
